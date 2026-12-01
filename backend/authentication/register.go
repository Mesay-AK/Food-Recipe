package authentication

import (
	"errors"
	"fmt"
	"food-recipe/database"
	"food-recipe/handler"
	"food-recipe/models"
)

func RegisterUser(name, email, password string) error {

	user := models.User{
		Name:     name,
		Email:    email,
		Password: password,
		Role:     "user",
	}

	err := models.ValidateUser(user)
	if err != nil {
		return err
	}

	_, err = database.GetUserByEmail(email)
	switch {
	case err == nil:
		return fmt.Errorf("email already exists")
	case !errors.Is(err, database.ErrUserNotFound):
		return fmt.Errorf("checking existing user: %w", err) // e.g. Hasura down: don't proceed
	}

	hashedPassword, err := handler.HashPassword(password)
	if err != nil {
		return err
	}

	user.Password = hashedPassword

	_, err = database.InsertUserIntoHasura(user)
	if err != nil {
		return fmt.Errorf("failed to insert user: %w", err)
	}

	return nil
}
