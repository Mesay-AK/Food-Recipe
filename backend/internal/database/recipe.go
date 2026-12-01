package database

import (
	"context"
	"fmt"

	"food-recipe/internal/models"
)

const insertRecipeMutation = `
	mutation ($object: recipes_insert_input!) {
		insert_recipes_one(object: $object) {
			id
			title
			recipe_images { id image_url is_featured }
		}
	}`

// InsertRecipeWithImages inserts a recipe and its images in one Hasura transaction.
func (c *Client) InsertRecipeWithImages(ctx context.Context, userID, title, description string, images []models.RecipeImage) (map[string]interface{}, error) {
	vars := map[string]interface{}{"object": map[string]interface{}{
		"user_id":       userID,
		"title":         title,
		"description":   description,
		"recipe_images": map[string]interface{}{"data": images},
	}}
	var data map[string]interface{}
	if err := c.query(ctx, insertRecipeMutation, vars, &data); err != nil {
		return nil, err
	}
	return data, nil
}

// RecipeImageInfo is an image together with the owner of its recipe.
type RecipeImageInfo struct {
	ID       int
	RecipeID int
	ImageURL string
	OwnerID  string
}

// GetRecipeImageWithOwner returns ErrNotFound if the image does not exist.
func (c *Client) GetRecipeImageWithOwner(ctx context.Context, imageID int) (RecipeImageInfo, error) {
	const q = `
		query ($where: recipe_images_bool_exp!) {
			recipe_images(where: $where, limit: 1) {
				id recipe_id image_url
				recipe { user_id }
			}
		}`
	var res struct {
		Images []struct {
			ID       int    `json:"id"`
			RecipeID int    `json:"recipe_id"`
			ImageURL string `json:"image_url"`
			Recipe   struct {
				UserID string `json:"user_id"`
			} `json:"recipe"`
		} `json:"recipe_images"`
	}
	if err := c.query(ctx, q, map[string]interface{}{"where": eq("id", imageID)}, &res); err != nil {
		return RecipeImageInfo{}, err
	}
	if len(res.Images) == 0 {
		return RecipeImageInfo{}, ErrNotFound
	}
	i := res.Images[0]
	return RecipeImageInfo{ID: i.ID, RecipeID: i.RecipeID, ImageURL: i.ImageURL, OwnerID: i.Recipe.UserID}, nil
}

// Recipe holds what the payment flow needs to know about a recipe.
type Recipe struct {
	ID      int
	Title   string
	OwnerID string
	Price   string // decimal string; empty or "0" means the recipe is free
}

// GetRecipe returns ErrNotFound if the recipe does not exist.
// NOTE: assumes a numeric `price` column on `recipes`.
func (c *Client) GetRecipe(ctx context.Context, recipeID int) (Recipe, error) {
	const q = `
		query ($where: recipes_bool_exp!) {
			recipes(where: $where, limit: 1) { id title user_id price }
		}`
	var res struct {
		Recipes []struct {
			ID     int        `json:"id"`
			Title  string     `json:"title"`
			UserID string     `json:"user_id"`
			Price  flexString `json:"price"`
		} `json:"recipes"`
	}
	if err := c.query(ctx, q, map[string]interface{}{"where": eq("id", recipeID)}, &res); err != nil {
		return Recipe{}, err
	}
	if len(res.Recipes) == 0 {
		return Recipe{}, ErrNotFound
	}
	r := res.Recipes[0]
	return Recipe{ID: r.ID, Title: r.Title, OwnerID: r.UserID, Price: string(r.Price)}, nil
}

// GetRecipeOwner returns the user id owning the recipe, or ErrNotFound.
func (c *Client) GetRecipeOwner(ctx context.Context, recipeID int) (string, error) {
	r, err := c.GetRecipe(ctx, recipeID)
	return r.OwnerID, err
}

// UpdateFeaturedImage marks newFeaturedID as featured and clears the flag on the
// recipe's other images, in a single Hasura transaction. It returns ErrNotFound if
// the image does not belong to the recipe.
func (c *Client) UpdateFeaturedImage(ctx context.Context, recipeID, newFeaturedID int) error {
	const q = `
		mutation ($target: recipe_images_bool_exp!, $others: recipe_images_bool_exp!) {
			set: update_recipe_images(where: $target, _set: {is_featured: true}) { affected_rows }
			unset: update_recipe_images(where: $others, _set: {is_featured: false}) { affected_rows }
		}`
	vars := map[string]interface{}{
		"target": and(eq("id", newFeaturedID), eq("recipe_id", recipeID)),
		"others": and(eq("recipe_id", recipeID), map[string]interface{}{"id": map[string]interface{}{"_neq": newFeaturedID}}),
	}
	var res struct {
		Set struct {
			AffectedRows int `json:"affected_rows"`
		} `json:"set"`
	}
	if err := c.query(ctx, q, vars, &res); err != nil {
		return fmt.Errorf("updating featured image: %w", err)
	}
	if res.Set.AffectedRows != 1 {
		return ErrNotFound
	}
	return nil
}

func (c *Client) DeleteRecipeImage(ctx context.Context, imageID int) error {
	const q = `
		mutation ($where: recipe_images_bool_exp!) {
			delete_recipe_images(where: $where) { affected_rows }
		}`
	var res struct {
		Delete struct {
			AffectedRows int `json:"affected_rows"`
		} `json:"delete_recipe_images"`
	}
	if err := c.query(ctx, q, map[string]interface{}{"where": eq("id", imageID)}, &res); err != nil {
		return fmt.Errorf("deleting image row: %w", err)
	}
	if res.Delete.AffectedRows == 0 {
		return ErrNotFound
	}
	return nil
}
