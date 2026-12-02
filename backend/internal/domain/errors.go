package domain

import "errors"

// Sentinel errors. Adapters translate their own failures into these, services return
// them (possibly wrapped), and the transport layer maps them to HTTP statuses with
// errors.Is. Nothing above the adapters needs to know which database is in use.
var (
	// Generic.
	ErrNotFound     = errors.New("not found")
	ErrForbidden    = errors.New("forbidden")
	ErrInvalidInput = errors.New("invalid input")
	ErrInvalidImage = errors.New("invalid image")

	// Accounts and sessions.
	ErrUserNotFound        = errors.New("user not found")
	ErrEmailTaken          = errors.New("email already registered")
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrInvalidResetToken   = errors.New("invalid or expired reset token")

	// Payments.
	ErrNotForSale       = errors.New("recipe is not for sale")
	ErrOwnRecipe        = errors.New("you cannot buy your own recipe")
	ErrAlreadyPurchased = errors.New("recipe already purchased")
	ErrAmountMismatch   = errors.New("paid amount does not match the purchase")
)
