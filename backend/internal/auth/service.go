// Package auth implements registration, login, session refresh and password reset.
package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"food-recipe/internal/database"
	"food-recipe/internal/models"
	"food-recipe/internal/token"

	"golang.org/x/crypto/bcrypt"
)

const resetTokenTTL = time.Hour

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

// Store is the persistence the service needs. *database.Client satisfies it.
type Store interface {
	GetUserByEmail(ctx context.Context, email string) (models.User, error)
	GetUserByID(ctx context.Context, id string) (models.User, error)
	InsertUser(ctx context.Context, user models.User) (models.User, error)
	StoreRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	RevokeAllRefreshTokens(ctx context.Context, userID string) error
	DeleteRefreshToken(ctx context.Context, tokenHash string) error
	ConsumeRefreshToken(ctx context.Context, tokenHash string) (string, error)
	StorePasswordResetRequest(ctx context.Context, userID, tokenHash string, ttl time.Duration) error
	ConsumePasswordResetToken(ctx context.Context, tokenHash string) (string, error)
	UpdateUserPassword(ctx context.Context, userID, hashedPassword string) error
}

// Mailer sends the password reset email.
type Mailer interface {
	SendPasswordReset(ctx context.Context, to, token string) error
}

type Service struct {
	store      Store
	tokens     *token.Manager
	mailer     Mailer
	bcryptCost int

	// verified when the user doesn't exist so response time doesn't reveal it
	dummyHash string
}

// Option customises a Service.
type Option func(*Service)

// WithBcryptCost sets the bcrypt work factor (default bcrypt.DefaultCost). Tests use a
// low cost to stay fast; production should keep the default.
func WithBcryptCost(cost int) Option { return func(s *Service) { s.bcryptCost = cost } }

func NewService(store Store, tokens *token.Manager, mailer Mailer, opts ...Option) (*Service, error) {
	s := &Service{store: store, tokens: tokens, mailer: mailer, bcryptCost: bcrypt.DefaultCost}
	for _, o := range opts {
		o(s)
	}
	dummy, err := hashPassword("dummy-password-for-timing", s.bcryptCost)
	if err != nil {
		return nil, err
	}
	s.dummyHash = dummy
	return s, nil
}

func (s *Service) Register(ctx context.Context, name, email, password string) error {
	user := models.User{
		Name:     name,
		Email:    models.NormalizeEmail(email),
		Password: password,
		Role:     "user",
	}
	if err := models.ValidateUser(user); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	_, err := s.store.GetUserByEmail(ctx, user.Email)
	switch {
	case err == nil:
		return ErrEmailTaken
	case !errors.Is(err, database.ErrUserNotFound):
		return fmt.Errorf("checking existing user: %w", err) // e.g. Hasura down: don't proceed
	}

	hashed, err := hashPassword(password, s.bcryptCost)
	if err != nil {
		return err
	}
	user.Password = hashed

	// The check above is racy; a unique constraint on users.email is the real guard.
	if _, err := s.store.InsertUser(ctx, user); err != nil {
		return fmt.Errorf("inserting user: %w", err)
	}
	return nil
}

// Login returns ErrInvalidCredentials for both an unknown email and a wrong password.
func (s *Service) Login(ctx context.Context, email, password string) (accessToken, refreshToken string, err error) {
	user, err := s.store.GetUserByEmail(ctx, models.NormalizeEmail(email))
	if errors.Is(err, database.ErrUserNotFound) {
		_ = verifyPassword(password, s.dummyHash)
		return "", "", ErrInvalidCredentials
	}
	if err != nil {
		return "", "", err // infrastructure failure, not the caller's fault
	}
	if err := verifyPassword(password, user.Password); err != nil {
		return "", "", ErrInvalidCredentials
	}
	return s.issueSession(ctx, user)
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	return s.store.DeleteRefreshToken(ctx, token.Hash(refreshToken))
}

// Refresh exchanges a refresh token for a new access token AND a new refresh token
// (rotation). The presented token is consumed, so it can only be used once.
//
// If a correctly signed, unexpired token is not in the database, it was already used
// (or revoked): that is treated as theft/replay and every session of that user is
// revoked.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (accessToken, newRefreshToken string, err error) {
	claims, err := s.tokens.ParseRefresh(refreshToken)
	if err != nil {
		return "", "", database.ErrInvalidRefreshToken
	}
	claimedUser := claims.HasuraClaims.UserID

	userID, err := s.store.ConsumeRefreshToken(ctx, token.Hash(refreshToken))
	if errors.Is(err, database.ErrInvalidRefreshToken) {
		slog.WarnContext(ctx, "refresh token replay: revoking all sessions", "user_id", claimedUser)
		if rerr := s.store.RevokeAllRefreshTokens(ctx, claimedUser); rerr != nil {
			slog.ErrorContext(ctx, "revoking sessions failed", "user_id", claimedUser, "error", rerr)
		}
		return "", "", database.ErrInvalidRefreshToken
	}
	if err != nil {
		return "", "", err
	}
	if userID != claimedUser {
		return "", "", database.ErrInvalidRefreshToken
	}

	// Re-read the user so role changes and deletions take effect at refresh time.
	user, err := s.store.GetUserByID(ctx, userID)
	if errors.Is(err, database.ErrUserNotFound) {
		return "", "", database.ErrInvalidRefreshToken
	}
	if err != nil {
		return "", "", err
	}
	return s.issueSession(ctx, user)
}

func (s *Service) issueSession(ctx context.Context, user models.User) (accessToken, refreshToken string, err error) {
	subject := token.Subject{ID: user.ID, Name: user.Name, Email: user.Email, Role: user.Role}

	if accessToken, err = s.tokens.NewAccess(subject); err != nil {
		return "", "", err
	}
	if refreshToken, err = s.tokens.NewRefresh(subject); err != nil {
		return "", "", err
	}
	if err := s.store.StoreRefreshToken(ctx, user.ID, token.Hash(refreshToken), time.Now().Add(token.RefreshTTL)); err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

// ForgotPassword emails a single-use reset link. Unknown emails return nil so the
// caller cannot be used to discover which addresses are registered.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.store.GetUserByEmail(ctx, models.NormalizeEmail(email))
	if errors.Is(err, database.ErrUserNotFound) {
		return nil
	}
	if err != nil {
		return err
	}

	raw, err := token.NewResetToken()
	if err != nil {
		return err
	}
	// Only the hash is stored; the raw token exists only in the email.
	if err := s.store.StorePasswordResetRequest(ctx, user.ID, token.Hash(raw), resetTokenTTL); err != nil {
		return err
	}
	return s.mailer.SendPasswordReset(ctx, user.Email, raw)
}

// ResetPassword consumes the token (single use), sets the new password and revokes all
// of the user's sessions.
func (s *Service) ResetPassword(ctx context.Context, resetToken, newPassword string) error {
	userID, err := s.store.ConsumePasswordResetToken(ctx, token.Hash(resetToken))
	if err != nil {
		return err
	}
	hashed, err := hashPassword(newPassword, s.bcryptCost)
	if err != nil {
		return err
	}
	if err := s.store.UpdateUserPassword(ctx, userID, hashed); err != nil {
		return err
	}
	return s.store.RevokeAllRefreshTokens(ctx, userID)
}
