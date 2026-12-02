package domain

import "strings"

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

// User is an account. PasswordHash is a bcrypt hash and never leaves the server.
type User struct {
	ID           string
	Name         string
	Email        string
	PasswordHash string
	Role         string
}

// Principal is the authenticated caller, as established from a verified token.
type Principal struct {
	UserID string
	Role   string
}

// NormalizeEmail trims and lowercases an address so lookups are consistent.
func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }
