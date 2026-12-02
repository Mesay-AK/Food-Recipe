// Package jwt issues and validates the signed session tokens. It is the only place that
// knows the token format, including the Hasura claims that let clients query Hasura
// directly under row-level permissions.
package jwt

import (
	"errors"
	"fmt"
	"time"

	"food-recipe/internal/domain"
	"food-recipe/internal/pkg/secret"

	gojwt "github.com/golang-jwt/jwt/v5"
)

const (
	accessTTL  = 15 * time.Minute
	refreshTTL = 7 * 24 * time.Hour
	issuer     = "hasura-auth"
)

// hasuraClaims are the session variables Hasura reads from the token. Hasura REQUIRES
// x-hasura-default-role and x-hasura-allowed-roles; without them every request is refused.
type hasuraClaims struct {
	UserID string `json:"x-hasura-user-id"`
	// The Hasura role requests run as. Always "user": that is the role the permissions in
	// hasura/metadata are written for. (An explicit x-hasura-role would override it.)
	DefaultRole string   `json:"x-hasura-default-role"`
	Roles       []string `json:"x-hasura-allowed-roles"`
	// The account's own role (user or admin), kept apart from the Hasura role. Custom
	// x-hasura-* claims are available to permission rules as session variables.
	AccountRole string `json:"x-hasura-account-role"`
}

type claims struct {
	Name         string       `json:"name"`
	Email        string       `json:"email"`
	HasuraClaims hasuraClaims `json:"https://hasura.io/jwt/claims"`
	gojwt.RegisteredClaims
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

// AccessTTL and RefreshTTL are how long issued tokens stay valid.
func (m *Manager) AccessTTL() time.Duration  { return accessTTL }
func (m *Manager) RefreshTTL() time.Duration { return refreshTTL }

func rolesFor(role string) []string {
	if role == domain.RoleAdmin {
		return []string{domain.RoleUser, domain.RoleAdmin}
	}
	return []string{domain.RoleUser}
}

func (m *Manager) NewAccess(u domain.User) (string, error)  { return m.issue(m.access, accessTTL, u) }
func (m *Manager) NewRefresh(u domain.User) (string, error) { return m.issue(m.refresh, refreshTTL, u) }

func (m *Manager) issue(key []byte, ttl time.Duration, u domain.User) (string, error) {
	// A random jti makes every token unique, even for the same user in the same second.
	jti, err := secret.RandomHex(16)
	if err != nil {
		return "", err
	}
	now := time.Now()
	c := &claims{
		Name:  u.Name,
		Email: u.Email,
		HasuraClaims: hasuraClaims{
			UserID:      u.ID,
			DefaultRole: domain.RoleUser,
			Roles:       rolesFor(u.Role),
			AccountRole: u.Role,
		},
		RegisteredClaims: gojwt.RegisteredClaims{
			ID:        jti,
			Issuer:    issuer,
			IssuedAt:  gojwt.NewNumericDate(now),
			ExpiresAt: gojwt.NewNumericDate(now.Add(ttl)),
		},
	}
	signed, err := gojwt.NewWithClaims(gojwt.SigningMethodHS256, c).SignedString(key)
	if err != nil {
		return "", fmt.Errorf("signing token: %w", err)
	}
	return signed, nil
}

// ParseAccess validates an access token's signature, algorithm, issuer and expiry.
func (m *Manager) ParseAccess(tokenString string) (domain.Principal, error) {
	return parse(tokenString, m.access)
}

// ParseRefresh does the same for refresh tokens.
func (m *Manager) ParseRefresh(tokenString string) (domain.Principal, error) {
	return parse(tokenString, m.refresh)
}

func parse(tokenString string, key []byte) (domain.Principal, error) {
	c := &claims{}
	_, err := gojwt.ParseWithClaims(tokenString, c,
		func(*gojwt.Token) (interface{}, error) { return key, nil },
		gojwt.WithValidMethods([]string{gojwt.SigningMethodHS256.Alg()}),
		gojwt.WithIssuer(issuer),
		gojwt.WithExpirationRequired(),
	)
	if err != nil {
		return domain.Principal{}, errors.New("invalid token")
	}
	if c.HasuraClaims.UserID == "" {
		return domain.Principal{}, errors.New("token has no user id")
	}
	return domain.Principal{UserID: c.HasuraClaims.UserID, Role: c.HasuraClaims.AccountRole}, nil
}
