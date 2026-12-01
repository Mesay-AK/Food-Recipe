package database

import (
	"context"
	"fmt"
	"time"

	"food-recipe/internal/models"
)

// InsertPendingPurchase records a purchase before the customer is sent to Chapa.
func (c *Client) InsertPendingPurchase(ctx context.Context, p models.Purchase) error {
	const q = `
		mutation ($object: purchases_insert_input!) {
			insert_purchases_one(object: $object) { __typename }
		}`
	vars := map[string]interface{}{"object": map[string]interface{}{
		"user_id":    p.UserID,
		"recipe_id":  p.RecipeID,
		"amount":     p.Amount,
		"status":     "pending",
		"tx_ref":     p.TxRef,
		"created_at": time.Now().UTC(),
	}}
	if err := c.query(ctx, q, vars, nil); err != nil {
		return fmt.Errorf("failed to save purchase: %w", err)
	}
	return nil
}

// GetPurchaseByTxRef returns ErrNotFound if there is no such purchase.
func (c *Client) GetPurchaseByTxRef(ctx context.Context, txRef string) (models.Purchase, error) {
	const q = `
		query ($where: purchases_bool_exp!) {
			purchases(where: $where, limit: 1) { id user_id recipe_id amount status tx_ref }
		}`
	var res struct {
		Purchases []struct {
			ID       flexString `json:"id"`
			UserID   string     `json:"user_id"`
			RecipeID flexString `json:"recipe_id"`
			Amount   flexString `json:"amount"`
			Status   string     `json:"status"`
			TxRef    string     `json:"tx_ref"`
		} `json:"purchases"`
	}
	if err := c.query(ctx, q, map[string]interface{}{"where": eq("tx_ref", txRef)}, &res); err != nil {
		return models.Purchase{}, err
	}
	if len(res.Purchases) == 0 {
		return models.Purchase{}, ErrNotFound
	}
	p := res.Purchases[0]
	return models.Purchase{
		ID: string(p.ID), UserID: p.UserID, RecipeID: int64(p.RecipeID.int()),
		Amount: string(p.Amount), Status: p.Status, TxRef: p.TxRef,
	}, nil
}

// HasSuccessfulPurchase reports whether the user already bought the recipe.
func (c *Client) HasSuccessfulPurchase(ctx context.Context, userID string, recipeID int) (bool, error) {
	const q = `
		query ($where: purchases_bool_exp!) {
			purchases(where: $where, limit: 1) { tx_ref }
		}`
	where := and(eq("user_id", userID), eq("recipe_id", recipeID), eq("status", "success"))
	var res struct {
		Purchases []struct{} `json:"purchases"`
	}
	if err := c.query(ctx, q, map[string]interface{}{"where": where}, &res); err != nil {
		return false, err
	}
	return len(res.Purchases) > 0, nil
}

// SetPendingPurchaseStatus moves a purchase from "pending" to status. It reports
// whether this call performed the transition, which makes webhook/verify handling
// idempotent: only the first caller sees true.
func (c *Client) SetPendingPurchaseStatus(ctx context.Context, txRef, status string) (bool, error) {
	const q = `
		mutation ($where: purchases_bool_exp!, $set: purchases_set_input!) {
			update_purchases(where: $where, _set: $set) { affected_rows }
		}`
	vars := map[string]interface{}{
		"where": and(eq("tx_ref", txRef), eq("status", "pending")),
		"set":   map[string]interface{}{"status": status},
	}
	var res struct {
		Update struct {
			AffectedRows int `json:"affected_rows"`
		} `json:"update_purchases"`
	}
	if err := c.query(ctx, q, vars, &res); err != nil {
		return false, fmt.Errorf("failed to update purchase: %w", err)
	}
	return res.Update.AffectedRows == 1, nil
}
