// Package token issues and validates the JWTs used for sessions, and provides helpers
// for opaque tokens (random values, hashing).
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"food-recipe/internal/models"

	"github.com/golang-jwt/jwt/v5"
)

const (
	AccessTTL  = 15 * time.Minute
	RefreshTTL = 7 * 24 * time.Hour
	issuer     = "hasura-auth"
)

// Subject is who a token is issued for.
type Subject struct {
	ID, Name, Email, Role string
}

// Manager signs and verifies tokens. Access and refresh tokens use different secrets
// so one can never be accepted as the other.
type Manager struct {
	access, refresh []byte
}

func NewManager(accessSecret, refreshSecret string) (*Manager, error) {
	if accessSecret == "" || refreshSecret == "" {
		return nil, errors.New("jwt secrets are required")
	}
	return &Manager{access: []byte(accessSecret), refresh: []byte(refreshSecret)}, nil
}

func rolesFor(role string) []string {
	if role == "admin" {
		return []string{"user", "admin"}
	}
	return []string{"user"}
}

func (m *Manager) NewAccess(s Subject) (string, error)  { return m.issue(m.access, AccessTTL, s) }
func (m *Manager) NewRefresh(s Subject) (string, error) { return m.issue(m.refresh, RefreshTTL, s) }

func (m *Manager) issue(key []byte, ttl time.Duration, s Subject) (string, error) {
	// A random jti makes every token unique, even for the same user in the same second.
	jti, err := RandomHex(16)
	if err != nil {
		return "", err
	}

	now := time.Now()
	claims := &models.Claims{
		Name:  s.Name,
		Email: s.Email,
		HasuraClaims: models.HasuraClaims{
			UserID: s.ID,
			Role:   s.Role,
			Roles:  rolesFor(s.Role),
		},
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Issuer:    issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
	if err != nil {
		return "", fmt.Errorf("signing token: %w", err)
	}
	return signed, nil
}

// ParseAccess validates an access token's signature, algorithm, issuer and expiry.
func (m *Manager) ParseAccess(tokenString string) (*models.Claims, error) {
	return parse(tokenString, m.access)
}

// ParseRefresh does the same for refresh tokens.
func (m *Manager) ParseRefresh(tokenString string) (*models.Claims, error) {
	return parse(tokenString, m.refresh)
}

func parse(tokenString string, key []byte) (*models.Claims, error) {
	claims := &models.Claims{}
	_, err := jwt.ParseWithClaims(tokenString, claims,
		func(*jwt.Token) (interface{}, error) { return key, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, errors.New("invalid token")
	}
	if claims.HasuraClaims.UserID == "" {
		return nil, errors.New("token has no user id")
	}
	return claims, nil
}

// Hash returns the hex SHA-256 of a token. Refresh and reset tokens are stored hashed
// so a database leak does not yield usable tokens.
func Hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// RandomHex returns n random bytes, hex encoded.
func RandomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("reading random bytes: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// NewResetToken returns an unguessable URL-safe token for password reset links.
func NewResetToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating reset token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
