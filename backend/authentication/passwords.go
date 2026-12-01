package authentication

import (
	"errors"
	"time"

	"food-recipe/database"
	"food-recipe/handler"
	"food-recipe/models"
)

const resetTokenTTL = time.Hour

// ForgotPassword emails a single-use reset link. Unknown emails return nil so the
// caller cannot be used to discover which addresses are registered.
func ForgotPassword(email models.Email) error {
	user, err := database.GetUserByEmail(models.NormalizeEmail(email.Email))
	if errors.Is(err, database.ErrUserNotFound) {
		return nil
	}
	if err != nil {
		return err
	}

	token, err := handler.GenerateResetToken()
	if err != nil {
		return err
	}
	// Only the hash is stored; the raw token exists only in the email.
	if err := database.StorePasswordResetRequest(user.ID, handler.HashToken(token), resetTokenTTL); err != nil {
		return err
	}
	return handler.SendResetEmail(user.Email, token)
}

// ResetPassword consumes the token (single use), sets the new password and revokes
// all of the user's sessions.
func ResetPassword(requestData models.ResetrequestData) error {
	userID, err := database.ConsumePasswordResetToken(handler.HashToken(requestData.Token))
	if err != nil {
		return err
	}

	hashedPassword, err := handler.HashPassword(requestData.Password)
	if err != nil {
		return err
	}
	if err := database.UpdateUserPassword(userID, hashedPassword); err != nil {
		return err
	}
	return database.RevokeAllRefreshTokens(userID)
}
