package authentication

import (
	"errors"
	"fmt"

	"food-recipe/database"
	"food-recipe/handler"
	"food-recipe/models"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrEmailTaken   = errors.New("email already registered")
)

func RegisterUser(name, email, password string) error {
	user := models.User{
		Name:     name,
		Email:    models.NormalizeEmail(email),
		Password: password,
		Role:     "user",
	}
	if err := models.ValidateUser(user); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	_, err := database.GetUserByEmail(user.Email)
	switch {
	case err == nil:
		return ErrEmailTaken
	case !errors.Is(err, database.ErrUserNotFound):
		return fmt.Errorf("checking existing user: %w", err) // e.g. Hasura down: don't proceed
	}

	hashedPassword, err := handler.HashPassword(password)
	if err != nil {
		return err
	}
	user.Password = hashedPassword

	// The check above is racy; a unique constraint on users.email is the real guard.
	if _, err := database.InsertUserIntoHasura(user); err != nil {
		return fmt.Errorf("failed to insert user: %w", err)
	}
	return nil
}
