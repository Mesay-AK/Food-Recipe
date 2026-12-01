package authentication

import (
	"time"

	"food-recipe/database"
	"food-recipe/handler"
	"food-recipe/models"
)

func rolesFor(role string) []string {
	if role == "admin" {
		return []string{"user", "admin"}
	}
	return []string{"user"}
}

// issueSession mints an access token and a new refresh token for the user and
// stores the refresh token's hash.
func issueSession(user models.User) (accessToken, refreshToken string, err error) {
	roles := rolesFor(user.Role)

	accessToken, err = handler.GenerateJWT(handler.AccessTokenTTL, false, user.Name, user.ID, user.Email, user.Role, roles)
	if err != nil {
		return "", "", err
	}
	refreshToken, err = handler.GenerateJWT(handler.RefreshTokenTTL, true, user.Name, user.ID, user.Email, user.Role, roles)
	if err != nil {
		return "", "", err
	}
	if err := database.StoreRefreshToken(user.ID, handler.HashToken(refreshToken), time.Now().Add(handler.RefreshTokenTTL)); err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}
