package domain

import (
	"errors"
	"fmt"
)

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

// detailed is a sentinel plus a message that is safe to show to the client. It matches
// the sentinel with errors.Is, so callers branch on the kind and never on the text.
type detailed struct {
	kind error
	msg  string
}

func (e *detailed) Error() string { return e.kind.Error() + ": " + e.msg }
func (e *detailed) Unwrap() error { return e.kind }

// Invalid returns an ErrInvalidInput carrying a client-safe explanation.
func Invalid(format string, args ...any) error {
	return &detailed{ErrInvalidInput, fmt.Sprintf(format, args...)}
}

// InvalidImage returns an ErrInvalidImage carrying a client-safe explanation.
func InvalidImage(format string, args ...any) error {
	return &detailed{ErrInvalidImage, fmt.Sprintf(format, args...)}
}

// Detail returns the client-safe explanation attached by Invalid/InvalidImage, or "".
func Detail(err error) string {
	var d *detailed
	if errors.As(err, &d) {
		return d.msg
	}
	return ""
}
