package authentication

import (
	"errors"
	"log"

	"food-recipe/database"
	"food-recipe/handler"
)

// RefreshSession exchanges a refresh token for a new access token AND a new refresh
// token (rotation). The presented token is consumed, so it can only be used once.
//
// If a correctly signed, unexpired token is not in the database, it was already
// used (or revoked): that is treated as theft/replay and every session of that user
// is revoked.
func RefreshSession(refreshToken string) (accessToken, newRefreshToken string, err error) {
	claims, err := handler.ParseRefreshToken(refreshToken)
	if err != nil {
		return "", "", database.ErrInvalidRefreshToken
	}

	userID, err := database.ConsumeRefreshToken(handler.HashToken(refreshToken))
	if errors.Is(err, database.ErrInvalidRefreshToken) {
		log.Printf("refresh token replay for user %s: revoking all sessions", claims.HasuraClaims.UserID)
		if rerr := database.RevokeAllRefreshTokens(claims.HasuraClaims.UserID); rerr != nil {
			log.Printf("revoking sessions for %s: %v", claims.HasuraClaims.UserID, rerr)
		}
		return "", "", database.ErrInvalidRefreshToken
	}
	if err != nil {
		return "", "", err
	}
	if userID != claims.HasuraClaims.UserID {
		return "", "", database.ErrInvalidRefreshToken
	}

	// Re-read the user so role changes and deletions take effect at refresh time.
	user, err := database.GetUserByID(userID)
	if errors.Is(err, database.ErrUserNotFound) {
		return "", "", database.ErrInvalidRefreshToken
	}
	if err != nil {
		return "", "", err
	}
	return issueSession(user)
}
