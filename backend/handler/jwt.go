package handler

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"food-recipe/models"
	"time"

	"github.com/dgrijalva/jwt-go"
)

// Set by Configure.
var secretKey, refreshSecretKey []byte

func GenerateJWT(expiry time.Duration, useRefreshSecret bool, name, userID, email, role string, allowedRoles []string) (string, error) {

	if len(secretKey) == 0 || len(refreshSecretKey) == 0 {
		return "", fmt.Errorf("jwt secrets are not configured")
	}

	var secretType []byte
	if useRefreshSecret {
		secretType = refreshSecretKey
	} else {
		secretType = secretKey
	}

	expirationTime := time.Now().Add(expiry)

	claims := &models.Claims{
		Name:  name,
		Email: email,
		HasuraClaims: models.HasuraClaims{
			UserID: userID,
			Role:   role,
			Roles:  allowedRoles,
		},
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expirationTime.Unix(),
			Issuer:    "hasura-auth",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(secretType)
	if err != nil {
		return "", fmt.Errorf("error signing the JWT token: %w", err)
	}

	return signedToken, nil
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

// ParseAccessToken validates an access token's signature (HS256 only) and expiry
// and returns its claims.
func ParseAccessToken(tokenString string) (*models.Claims, error) {
	if len(secretKey) == 0 {
		return nil, fmt.Errorf("jwt secret is not configured")
	}

	claims := &models.Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return secretKey, nil
	})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	if claims.HasuraClaims.UserID == "" {
		return nil, fmt.Errorf("token has no user id")
	}
	return claims, nil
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
