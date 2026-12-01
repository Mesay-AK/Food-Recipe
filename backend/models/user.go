package models

import (
	"fmt"
	validator "github.com/go-playground/validator/v10"
)

var validate = validator.New()

type User struct {
	ID       string `json:"id"`
	Name     string `json:"name" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72"`
	Role     string `json:"role" validate:"required"`
}

type LoginDetails struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

// bcrypt ignores everything after 72 bytes, so cap the length.
type ResetrequestData struct {
	Token    string `json:"token" binding:"required,min=5" validate:"required,min=5"`
	Password string `json:"password" binding:"required,min=8,max=72" validate:"required,min=8,max=72"`
}

type Email struct {
	Email string `json:"email" binding:"required,email" validate:"required,email"`
}

func ValidateUser(user User) error {
	err := validate.Struct(user)
	if err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			firstErr := validationErrors[0]
			return fmt.Errorf("field '%s' failed validation: %s", firstErr.Field(), firstErr.Tag())
		}
		return err
	}
	return nil
}
