package models

import (
	"fmt"
	"strings"

	validator "github.com/go-playground/validator/v10"
)

// All request validation uses the `binding` tag (Gin's default), including the
// manual ValidateUser below, so there is a single convention.
var validate = func() *validator.Validate {
	v := validator.New()
	v.SetTagName("binding")
	return v
}()

// NormalizeEmail trims and lowercases an address so lookups are consistent.
func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// bcrypt ignores everything after 72 bytes, so passwords are capped there.
type RegisterRequest struct {
	Name     string `json:"name" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type User struct {
	ID       string `json:"id"`
	Name     string `json:"name" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,min=8,max=72"`
	Role     string `json:"role" binding:"required"`
}

type LoginDetails struct {
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,max=72"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" binding:"required,min=5,max=200"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email,max=254"`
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
