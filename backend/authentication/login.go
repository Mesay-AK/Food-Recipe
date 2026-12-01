package authentication

import (
	"errors"

	"food-recipe/database"
	"food-recipe/handler"
	"food-recipe/models"
)

// ErrInvalidCredentials is returned for both unknown email and wrong password so the
// response can't be used to discover which emails are registered.
var ErrInvalidCredentials = errors.New("invalid email or password")

// dummyHash is verified when the user doesn't exist so that response time doesn't
// reveal it either.
var dummyHash, _ = handler.HashPassword("dummy-password-for-timing")

func LoginUser(email, password string) (accessToken, refreshToken string, err error) {
	user, err := database.GetUserByEmail(models.NormalizeEmail(email))
	if errors.Is(err, database.ErrUserNotFound) {
		_ = handler.VerifyPassword(password, dummyHash)
		return "", "", ErrInvalidCredentials
	}
	if err != nil {
		return "", "", err // infrastructure failure, not the caller's fault
	}

	if err := handler.VerifyPassword(password, user.Password); err != nil {
		return "", "", ErrInvalidCredentials
	}
	return issueSession(user)
}

func Logout(refreshToken string) error {
	return database.DeleteRefreshToken(handler.HashToken(refreshToken))
}
