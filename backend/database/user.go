package database

import (
	"errors"
	"fmt"
	"time"

	"food-recipe/models"
)

var ErrUserNotFound = errors.New("user not found")

func getUser(where map[string]interface{}) (models.User, error) {
	const q = `
		query ($where: users_bool_exp!) {
			users(where: $where, limit: 1) { id name email password role }
		}`
	var res struct {
		Users []models.User `json:"users"`
	}
	if err := hasuraQuery(q, map[string]interface{}{"where": where}, &res); err != nil {
		return models.User{}, fmt.Errorf("failed to fetch user: %w", err)
	}
	if len(res.Users) == 0 {
		return models.User{}, ErrUserNotFound
	}
	return res.Users[0], nil
}

func GetUserByEmail(email string) (models.User, error) { return getUser(eq("email", email)) }
func GetUserByID(id string) (models.User, error)       { return getUser(eq("id", id)) }

func InsertUserIntoHasura(user models.User) (models.User, error) {
	const q = `
		mutation ($object: users_insert_input!) {
			insert_users_one(object: $object) { id name email role }
		}`
	vars := map[string]interface{}{"object": map[string]interface{}{
		"name": user.Name, "email": user.Email, "password": user.Password, "role": user.Role,
	}}
	var res struct {
		User models.User `json:"insert_users_one"`
	}
	if err := hasuraQuery(q, vars, &res); err != nil {
		return models.User{}, fmt.Errorf("failed to insert user: %w", err)
	}
	return res.User, nil
}

func StoreRefreshToken(userID, refreshToken string) error {
	if err := RemoveOldRefreshTokens(userID); err != nil {
		return fmt.Errorf("failed to remove old refresh tokens: %w", err)
	}
	const q = `
		mutation ($object: refresh_tokens_insert_input!) {
			insert_refresh_tokens_one(object: $object) { __typename }
		}`
	vars := map[string]interface{}{"object": map[string]interface{}{
		"user_id": userID, "token": refreshToken, "expires_at": time.Now().Add(7 * 24 * time.Hour),
	}}
	if err := hasuraQuery(q, vars, nil); err != nil {
		return fmt.Errorf("failed to store refresh token: %w", err)
	}
	return nil
}

// RemoveOldRefreshTokens deletes every refresh token of the user (also used to
// revoke all sessions after a password reset).
func RemoveOldRefreshTokens(userID string) error {
	const q = `
		mutation ($where: refresh_tokens_bool_exp!) {
			delete_refresh_tokens(where: $where) { affected_rows }
		}`
	return hasuraQuery(q, map[string]interface{}{"where": eq("user_id", userID)}, nil)
}

func DeleteRefreshToken(token string) error {
	const q = `
		mutation ($where: refresh_tokens_bool_exp!) {
			delete_refresh_tokens(where: $where) { affected_rows }
		}`
	return hasuraQuery(q, map[string]interface{}{"where": eq("token", token)}, nil)
}

func ValidateRefreshToken(token string) (string, string, string, error) {
	const q = `
		query ($where: refresh_tokens_bool_exp!) {
			refresh_tokens(where: $where, limit: 1) {
				user { id name email }
				expires_at
			}
		}`
	var res struct {
		RefreshTokens []struct {
			User struct {
				ID    string `json:"id"`
				Name  string `json:"name"`
				Email string `json:"email"`
			} `json:"user"`
			ExpiresAt time.Time `json:"expires_at"`
		} `json:"refresh_tokens"`
	}
	if err := hasuraQuery(q, map[string]interface{}{"where": eq("token", token)}, &res); err != nil {
		return "", "", "", fmt.Errorf("failed to validate refresh token: %w", err)
	}
	if len(res.RefreshTokens) == 0 {
		return "", "", "", errors.New("refresh token not found")
	}
	rt := res.RefreshTokens[0]
	if time.Now().After(rt.ExpiresAt) {
		return "", "", "", errors.New("refresh token has expired")
	}
	return rt.User.ID, rt.User.Name, rt.User.Email, nil
}

// StorePasswordResetRequest stores the HASH of a reset token.
func StorePasswordResetRequest(userID, tokenHash string, ttl time.Duration) error {
	const q = `
		mutation ($object: reset_requests_insert_input!) {
			insert_reset_requests_one(object: $object) { __typename }
		}`
	vars := map[string]interface{}{"object": map[string]interface{}{
		"user_id": userID, "token": tokenHash, "expiration_time": time.Now().Add(ttl),
	}}
	if err := hasuraQuery(q, vars, nil); err != nil {
		return fmt.Errorf("failed to store reset request: %w", err)
	}
	return nil
}

var ErrInvalidResetToken = errors.New("invalid or expired reset token")

// ConsumePasswordResetToken atomically deletes the token (single use) and returns
// the owning user id if it had not expired.
func ConsumePasswordResetToken(tokenHash string) (string, error) {
	const q = `
		mutation ($where: reset_requests_bool_exp!) {
			delete_reset_requests(where: $where) {
				returning { user_id expiration_time }
			}
		}`
	var res struct {
		Delete struct {
			Returning []struct {
				UserID         string    `json:"user_id"`
				ExpirationTime time.Time `json:"expiration_time"`
			} `json:"returning"`
		} `json:"delete_reset_requests"`
	}
	if err := hasuraQuery(q, map[string]interface{}{"where": eq("token", tokenHash)}, &res); err != nil {
		return "", fmt.Errorf("failed to consume reset token: %w", err)
	}
	if len(res.Delete.Returning) == 0 || time.Now().After(res.Delete.Returning[0].ExpirationTime) {
		return "", ErrInvalidResetToken
	}
	return res.Delete.Returning[0].UserID, nil
}

func UpdateUserPassword(userID, hashedPassword string) error {
	const q = `
		mutation ($where: users_bool_exp!, $set: users_set_input!) {
			update_users(where: $where, _set: $set) { affected_rows }
		}`
	vars := map[string]interface{}{
		"where": eq("id", userID),
		"set":   map[string]interface{}{"password": hashedPassword},
	}
	var res struct {
		Update struct {
			AffectedRows int `json:"affected_rows"`
		} `json:"update_users"`
	}
	if err := hasuraQuery(q, vars, &res); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}
	if res.Update.AffectedRows != 1 {
		return ErrUserNotFound
	}
	return nil
}
