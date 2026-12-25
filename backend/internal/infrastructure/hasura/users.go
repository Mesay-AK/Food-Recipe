package hasura

import (
	"context"
	"fmt"
	"time"

	"food-recipe/internal/domain"
)

// userRow is the users table as Hasura returns it.
type userRow struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (r userRow) user() domain.User {
	return domain.User{ID: r.ID, Name: r.Name, Email: r.Email, PasswordHash: r.Password, Role: r.Role}
}

func (c *Client) getUser(ctx context.Context, where map[string]interface{}) (domain.User, error) {
	const q = `
		query ($where: users_bool_exp!) {
			users(where: $where, limit: 1) { id name email password role }
		}`
	var res struct {
		Users []userRow `json:"users"`
	}
	if err := c.query(ctx, q, map[string]interface{}{"where": where}, &res); err != nil {
		return domain.User{}, fmt.Errorf("failed to fetch user: %w", err)
	}
	if len(res.Users) == 0 {
		return domain.User{}, domain.ErrUserNotFound
	}
	return res.Users[0].user(), nil
}

func (c *Client) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	return c.getUser(ctx, eq("email", email))
}

func (c *Client) GetUserByID(ctx context.Context, id string) (domain.User, error) {
	return c.getUser(ctx, eq("id", id))
}

func (c *Client) InsertUser(ctx context.Context, user domain.User) (domain.User, error) {
	const q = `
		mutation ($object: users_insert_input!) {
			insert_users_one(object: $object) { id name email role }
		}`
	vars := map[string]interface{}{"object": map[string]interface{}{
		"name": user.Name, "email": user.Email, "password": user.PasswordHash, "role": user.Role,
	}}
	var res struct {
		User userRow `json:"insert_users_one"`
	}
	if err := c.query(ctx, q, vars, &res); err != nil {
		return domain.User{}, fmt.Errorf("failed to insert user: %w", err)
	}
	return res.User.user(), nil
}

// StoreRefreshToken stores the HASH of a refresh token. Users may have several active
// sessions; only their expired tokens are pruned here.
func (c *Client) StoreRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	const prune = `
		mutation ($where: refresh_tokens_bool_exp!) {
			delete_refresh_tokens(where: $where) { affected_rows }
		}`
	expired := and(eq("user_id", userID), map[string]interface{}{"expires_at": map[string]interface{}{"_lt": time.Now()}})
	if err := c.query(ctx, prune, map[string]interface{}{"where": expired}, nil); err != nil {
		return fmt.Errorf("failed to prune expired refresh tokens: %w", err)
	}

	const q = `
		mutation ($object: refresh_tokens_insert_input!) {
			insert_refresh_tokens_one(object: $object) { __typename }
		}`
	vars := map[string]interface{}{"object": map[string]interface{}{
		"user_id": userID, "token": tokenHash, "expires_at": expiresAt,
	}}
	if err := c.query(ctx, q, vars, nil); err != nil {
		return fmt.Errorf("failed to store refresh token: %w", err)
	}
	return nil
}

const deleteRefreshTokens = `
	mutation ($where: refresh_tokens_bool_exp!) {
		delete_refresh_tokens(where: $where) { affected_rows }
	}`

// RevokeAllRefreshTokens ends every session of the user (password reset, token replay).
func (c *Client) RevokeAllRefreshTokens(ctx context.Context, userID string) error {
	return c.query(ctx, deleteRefreshTokens, map[string]interface{}{"where": eq("user_id", userID)}, nil)
}

func (c *Client) DeleteRefreshToken(ctx context.Context, tokenHash string) error {
	return c.query(ctx, deleteRefreshTokens, map[string]interface{}{"where": eq("token", tokenHash)}, nil)
}

// ConsumeRefreshToken atomically deletes the token (each refresh token is single
// use) and returns its owner. Unknown or expired tokens yield ErrInvalidRefreshToken.
func (c *Client) ConsumeRefreshToken(ctx context.Context, tokenHash string) (string, error) {
	const q = `
		mutation ($where: refresh_tokens_bool_exp!) {
			delete_refresh_tokens(where: $where) {
				returning { user_id expires_at }
			}
		}`
	var res struct {
		Delete struct {
			Returning []struct {
				UserID    string    `json:"user_id"`
				ExpiresAt time.Time `json:"expires_at"`
			} `json:"returning"`
		} `json:"delete_refresh_tokens"`
	}
	if err := c.query(ctx, q, map[string]interface{}{"where": eq("token", tokenHash)}, &res); err != nil {
		return "", fmt.Errorf("failed to consume refresh token: %w", err)
	}
	if len(res.Delete.Returning) == 0 || time.Now().After(res.Delete.Returning[0].ExpiresAt) {
		return "", domain.ErrInvalidRefreshToken
	}
	return res.Delete.Returning[0].UserID, nil
}

// StorePasswordResetRequest stores the HASH of a reset token.
func (c *Client) StorePasswordResetRequest(ctx context.Context, userID, tokenHash string, ttl time.Duration) error {
	const q = `
		mutation ($object: reset_requests_insert_input!) {
			insert_reset_requests_one(object: $object) { __typename }
		}`
	vars := map[string]interface{}{"object": map[string]interface{}{
		"user_id": userID, "token": tokenHash, "expiration_time": time.Now().Add(ttl),
	}}
	if err := c.query(ctx, q, vars, nil); err != nil {
		return fmt.Errorf("failed to store reset request: %w", err)
	}
	return nil
}

// ConsumePasswordResetToken atomically deletes the token (single use) and returns
// the owning user id if it had not expired.
func (c *Client) ConsumePasswordResetToken(ctx context.Context, tokenHash string) (string, error) {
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
	if err := c.query(ctx, q, map[string]interface{}{"where": eq("token", tokenHash)}, &res); err != nil {
		return "", fmt.Errorf("failed to consume reset token: %w", err)
	}
	if len(res.Delete.Returning) == 0 || time.Now().After(res.Delete.Returning[0].ExpirationTime) {
		return "", domain.ErrInvalidResetToken
	}
	return res.Delete.Returning[0].UserID, nil
}

func (c *Client) UpdateUserPassword(ctx context.Context, userID, passwordHash string) error {
	const q = `
		mutation ($where: users_bool_exp!, $set: users_set_input!) {
			update_users(where: $where, _set: $set) { affected_rows }
		}`
	vars := map[string]interface{}{
		"where": eq("id", userID),
		"set":   map[string]interface{}{"password": passwordHash},
	}
	var res struct {
		Update struct {
			AffectedRows int `json:"affected_rows"`
		} `json:"update_users"`
	}
	if err := c.query(ctx, q, vars, &res); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}
	if res.Update.AffectedRows != 1 {
		return domain.ErrUserNotFound
	}
	return nil
}

// DeleteExpiredTokens removes refresh tokens and password-reset requests that can no longer
// be used, and returns how many rows went. Both are removed in one Hasura transaction.
func (c *Client) DeleteExpiredTokens(ctx context.Context) (int, error) {
	const q = `
		mutation ($now: timestamptz!) {
			sessions: delete_refresh_tokens(where: {expires_at: {_lt: $now}}) { affected_rows }
			resets: delete_reset_requests(where: {expiration_time: {_lt: $now}}) { affected_rows }
		}`
	var res struct {
		Sessions struct {
			AffectedRows int `json:"affected_rows"`
		} `json:"sessions"`
		Resets struct {
			AffectedRows int `json:"affected_rows"`
		} `json:"resets"`
	}
	if err := c.query(ctx, q, map[string]interface{}{"now": time.Now().UTC()}, &res); err != nil {
		return 0, fmt.Errorf("deleting expired tokens: %w", err)
	}
	return res.Sessions.AffectedRows + res.Resets.AffectedRows, nil
}
