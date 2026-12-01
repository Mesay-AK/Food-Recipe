package handler

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"food-recipe/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Set by Configure.
var secretKey, refreshSecretKey []byte

const (
	AccessTokenTTL  = 15 * time.Minute
	RefreshTokenTTL = 7 * 24 * time.Hour
	jwtIssuer       = "hasura-auth"
)

func GenerateJWT(expiry time.Duration, useRefreshSecret bool, name, userID, email, role string, allowedRoles []string) (string, error) {
	if len(secretKey) == 0 || len(refreshSecretKey) == 0 {
		return "", fmt.Errorf("jwt secrets are not configured")
	}

	key := secretKey
	if useRefreshSecret {
		key = refreshSecretKey
	}

	// A random jti makes every token unique, even for the same user in the same second.
	jti, err := RandomHex(16)
	if err != nil {
		return "", err
	}

	now := time.Now()
	claims := &models.Claims{
		Name:  name,
		Email: email,
		HasuraClaims: models.HasuraClaims{
			UserID: userID,
			Role:   role,
			Roles:  allowedRoles,
		},
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Issuer:    jwtIssuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(expiry)),
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
	if err != nil {
		return "", fmt.Errorf("error signing the JWT token: %w", err)
	}
	return signed, nil
}

func GenerateResetToken() (string, error) {

	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", fmt.Errorf("failed to generate reset token: %w", err)
	}

	token := base64.URLEncoding.EncodeToString(bytes)

	return token, nil
}

func parseToken(tokenString string, key []byte) (*models.Claims, error) {
	if len(key) == 0 {
		return nil, fmt.Errorf("jwt secret is not configured")
	}
	claims := &models.Claims{}
	_, err := jwt.ParseWithClaims(tokenString, claims,
		func(*jwt.Token) (interface{}, error) { return key, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(jwtIssuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, fmt.Errorf("invalid token")
	}
	if claims.HasuraClaims.UserID == "" {
		return nil, fmt.Errorf("token has no user id")
	}
	return claims, nil
}

// ParseAccessToken validates an access token's signature, algorithm, issuer and expiry.
func ParseAccessToken(tokenString string) (*models.Claims, error) {
	return parseToken(tokenString, secretKey)
}

// ParseRefreshToken does the same for refresh tokens (which use a separate secret).
func ParseRefreshToken(tokenString string) (*models.Claims, error) {
	return parseToken(tokenString, refreshSecretKey)
}

// HashToken returns the hex SHA-256 of a token. Reset tokens are stored hashed so a
// database leak does not yield usable tokens.
func HashToken(token string) string {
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
