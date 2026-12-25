// Package auth implements registration, login, session refresh and password reset.
package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"food-recipe/internal/domain"
	"food-recipe/internal/pkg/secret"

	validator "github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"
)

const (
	resetTokenTTL = time.Hour

	minPasswordLen = 8
	maxPasswordLen = 72 // bytes; bcrypt ignores everything after this
	maxEmailLen    = 254
)

// Store is the persistence the service needs.
type Store interface {
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
	GetUserByID(ctx context.Context, id string) (domain.User, error)
	InsertUser(ctx context.Context, user domain.User) (domain.User, error)
	StoreRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	RevokeAllRefreshTokens(ctx context.Context, userID string) error
	DeleteRefreshToken(ctx context.Context, tokenHash string) error
	// ConsumeRefreshToken deletes the token and returns its owner, or
	// domain.ErrInvalidRefreshToken if it is unknown or expired.
	ConsumeRefreshToken(ctx context.Context, tokenHash string) (string, error)
	StorePasswordResetRequest(ctx context.Context, userID, tokenHash string, ttl time.Duration) error
	// ConsumePasswordResetToken deletes the token and returns its owner, or
	// domain.ErrInvalidResetToken if it is unknown or expired.
	ConsumePasswordResetToken(ctx context.Context, tokenHash string) (string, error)
	UpdateUserPassword(ctx context.Context, userID, passwordHash string) error
	// DeleteExpiredTokens removes refresh and reset tokens past their expiry and returns how many.
	DeleteExpiredTokens(ctx context.Context) (int, error)
}

// Tokens issues and checks session tokens.
type Tokens interface {
	NewAccess(u domain.User) (string, error)
	NewRefresh(u domain.User) (string, error)
	ParseRefresh(token string) (domain.Principal, error)
	RefreshTTL() time.Duration
}

// Mailer sends the password reset email.
type Mailer interface {
	SendPasswordReset(ctx context.Context, to, token string) error
}

// Session is what a successful login or refresh yields.
type Session struct {
	AccessToken      string
	RefreshToken     string
	RefreshExpiresAt time.Time
}

// RegisterInput is a sign-up request. The role is never chosen by the caller.
type RegisterInput struct {
	Name     string `validate:"required,min=3,max=50"`
	Email    string `validate:"required,email,max=254"`
	Password string
}

var validate = validator.New()

type Service struct {
	store      Store
	tokens     Tokens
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

func NewService(store Store, tokens Tokens, mailer Mailer, opts ...Option) (*Service, error) {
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

func validatePassword(password string) error {
	if utf8.RuneCountInString(password) < minPasswordLen || len(password) > maxPasswordLen {
		return domain.Invalid("password must be %d-%d characters", minPasswordLen, maxPasswordLen)
	}
	return nil
}

func (s *Service) Register(ctx context.Context, in RegisterInput) error {
	in.Email = domain.NormalizeEmail(in.Email)
	if err := validate.Struct(in); err != nil {
		var verrs validator.ValidationErrors
		if errors.As(err, &verrs) {
			return domain.Invalid("%s is invalid (%s)", strings.ToLower(verrs[0].Field()), verrs[0].Tag())
		}
		return domain.Invalid("invalid registration details")
	}
	if err := validatePassword(in.Password); err != nil {
		return err
	}

	_, err := s.store.GetUserByEmail(ctx, in.Email)
	switch {
	case err == nil:
		return domain.ErrEmailTaken
	case !errors.Is(err, domain.ErrUserNotFound):
		return fmt.Errorf("checking existing user: %w", err) // e.g. Hasura down: don't proceed
	}

	hashed, err := hashPassword(in.Password, s.bcryptCost)
	if err != nil {
		return err
	}

	// The check above is racy; a unique constraint on users.email is the real guard.
	user := domain.User{Name: in.Name, Email: in.Email, PasswordHash: hashed, Role: domain.RoleUser}
	if _, err := s.store.InsertUser(ctx, user); err != nil {
		return fmt.Errorf("inserting user: %w", err)
	}
	return nil
}

// Login returns domain.ErrInvalidCredentials for both an unknown email and a wrong
// password.
func (s *Service) Login(ctx context.Context, email, password string) (Session, error) {
	email = domain.NormalizeEmail(email)
	if email == "" || len(email) > maxEmailLen || password == "" || len(password) > maxPasswordLen {
		return Session{}, domain.ErrInvalidCredentials
	}

	user, err := s.store.GetUserByEmail(ctx, email)
	if errors.Is(err, domain.ErrUserNotFound) {
		_ = verifyPassword(password, s.dummyHash)
		return Session{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, err // infrastructure failure, not the caller's fault
	}
	if err := verifyPassword(password, user.PasswordHash); err != nil {
		return Session{}, domain.ErrInvalidCredentials
	}
	return s.issueSession(ctx, user)
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	return s.store.DeleteRefreshToken(ctx, secret.Hash(refreshToken))
}

// Refresh exchanges a refresh token for a new session (rotation): the presented token
// is consumed, so it can only be used once.
//
// If a correctly signed, unexpired token is not in the database, it was already used
// (or revoked): that is treated as theft/replay and every session of that user is
// revoked.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (Session, error) {
	principal, err := s.tokens.ParseRefresh(refreshToken)
	if err != nil {
		return Session{}, domain.ErrInvalidRefreshToken
	}
	claimedUser := principal.UserID

	userID, err := s.store.ConsumeRefreshToken(ctx, secret.Hash(refreshToken))
	if errors.Is(err, domain.ErrInvalidRefreshToken) {
		slog.WarnContext(ctx, "refresh token replay: revoking all sessions", "user_id", claimedUser)
		if rerr := s.store.RevokeAllRefreshTokens(ctx, claimedUser); rerr != nil {
			slog.ErrorContext(ctx, "revoking sessions failed", "user_id", claimedUser, "error", rerr)
		}
		return Session{}, domain.ErrInvalidRefreshToken
	}
	if err != nil {
		return Session{}, err
	}
	if userID != claimedUser {
		return Session{}, domain.ErrInvalidRefreshToken
	}

	// Re-read the user so role changes and deletions take effect at refresh time.
	user, err := s.store.GetUserByID(ctx, userID)
	if errors.Is(err, domain.ErrUserNotFound) {
		return Session{}, domain.ErrInvalidRefreshToken
	}
	if err != nil {
		return Session{}, err
	}
	return s.issueSession(ctx, user)
}

func (s *Service) issueSession(ctx context.Context, user domain.User) (Session, error) {
	access, err := s.tokens.NewAccess(user)
	if err != nil {
		return Session{}, err
	}
	refresh, err := s.tokens.NewRefresh(user)
	if err != nil {
		return Session{}, err
	}
	expires := time.Now().Add(s.tokens.RefreshTTL())
	if err := s.store.StoreRefreshToken(ctx, user.ID, secret.Hash(refresh), expires); err != nil {
		return Session{}, err
	}
	return Session{AccessToken: access, RefreshToken: refresh, RefreshExpiresAt: expires}, nil
}

// ForgotPassword emails a single-use reset link. Unknown emails return nil so the
// caller cannot be used to discover which addresses are registered.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.store.GetUserByEmail(ctx, domain.NormalizeEmail(email))
	if errors.Is(err, domain.ErrUserNotFound) {
		return nil
	}
	if err != nil {
		return err
	}

	raw, err := secret.NewURLToken()
	if err != nil {
		return err
	}
	// Only the hash is stored; the raw token exists only in the email.
	if err := s.store.StorePasswordResetRequest(ctx, user.ID, secret.Hash(raw), resetTokenTTL); err != nil {
		return err
	}
	return s.mailer.SendPasswordReset(ctx, user.Email, raw)
}

// ResetPassword consumes the token (single use), sets the new password and revokes all
// of the user's sessions. The password is validated first so a typo doesn't burn the
// token.
func (s *Service) ResetPassword(ctx context.Context, resetToken, newPassword string) error {
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	userID, err := s.store.ConsumePasswordResetToken(ctx, secret.Hash(resetToken))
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

// PurgeExpiredTokens deletes refresh and password-reset tokens that can no longer be used. It
// is housekeeping for the scheduled cleanup; expired tokens are already refused on use.
func (s *Service) PurgeExpiredTokens(ctx context.Context) (int, error) {
	return s.store.DeleteExpiredTokens(ctx)
}
