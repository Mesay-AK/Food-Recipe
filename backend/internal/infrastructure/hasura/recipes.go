package hasura

import (
	"context"
	"fmt"

	"food-recipe/internal/domain"
)

// GetRecipeImageWithOwner returns the image and the id of the user who owns its
// recipe, or domain.ErrNotFound.
func (c *Client) GetRecipeImageWithOwner(ctx context.Context, imageID int) (domain.RecipeImage, string, error) {
	const q = `
		query ($where: recipe_images_bool_exp!) {
			recipe_images(where: $where, limit: 1) {
				id recipe_id image_url is_featured
				recipe { user_id }
			}
		}`
	var res struct {
		Images []struct {
			ID         int    `json:"id"`
			RecipeID   int    `json:"recipe_id"`
			ImageURL   string `json:"image_url"`
			IsFeatured bool   `json:"is_featured"`
			Recipe     struct {
				UserID string `json:"user_id"`
			} `json:"recipe"`
		} `json:"recipe_images"`
	}
	if err := c.query(ctx, q, map[string]interface{}{"where": eq("id", imageID)}, &res); err != nil {
		return domain.RecipeImage{}, "", err
	}
	if len(res.Images) == 0 {
		return domain.RecipeImage{}, "", domain.ErrNotFound
	}
	i := res.Images[0]
	return domain.RecipeImage{ID: i.ID, RecipeID: i.RecipeID, URL: i.ImageURL, IsFeatured: i.IsFeatured}, i.Recipe.UserID, nil
}

// GetRecipe returns the recipe without its images, or domain.ErrNotFound.
// NOTE: assumes a numeric `price` column on `recipes`.
func (c *Client) GetRecipe(ctx context.Context, recipeID int) (domain.Recipe, error) {
	const q = `
		query ($where: recipes_bool_exp!) {
			recipes(where: $where, limit: 1) { id title description user_id price }
		}`
	var res struct {
		Recipes []struct {
			ID          int        `json:"id"`
			Title       string     `json:"title"`
			Description string     `json:"description"`
			UserID      string     `json:"user_id"`
			Price       flexString `json:"price"`
		} `json:"recipes"`
	}
	if err := c.query(ctx, q, map[string]interface{}{"where": eq("id", recipeID)}, &res); err != nil {
		return domain.Recipe{}, err
	}
	if len(res.Recipes) == 0 {
		return domain.Recipe{}, domain.ErrNotFound
	}
	r := res.Recipes[0]
	return domain.Recipe{ID: r.ID, Title: r.Title, Description: r.Description, OwnerID: r.UserID, Price: string(r.Price)}, nil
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
		return domain.ErrNotFound
	}
	return nil
}

// InsertRecipeImage stores one photo row for a recipe whose file is already uploaded.
func (c *Client) InsertRecipeImage(ctx context.Context, recipeID int, imageURL string, featured bool) (domain.RecipeImage, error) {
	const q = `
		mutation ($object: recipe_images_insert_input!) {
			insert_recipe_images_one(object: $object) { id recipe_id image_url is_featured }
		}`
	vars := map[string]interface{}{"object": map[string]interface{}{
		"recipe_id": recipeID, "image_url": imageURL, "is_featured": featured,
	}}
	var res struct {
		Image struct {
			ID         int    `json:"id"`
			RecipeID   int    `json:"recipe_id"`
			ImageURL   string `json:"image_url"`
			IsFeatured bool   `json:"is_featured"`
		} `json:"insert_recipe_images_one"`
	}
	if err := c.query(ctx, q, vars, &res); err != nil {
		return domain.RecipeImage{}, fmt.Errorf("inserting image row: %w", err)
	}
	i := res.Image
	return domain.RecipeImage{ID: i.ID, RecipeID: i.RecipeID, URL: i.ImageURL, IsFeatured: i.IsFeatured}, nil
}

// CountRecipeImages returns how many photos the recipe has.
func (c *Client) CountRecipeImages(ctx context.Context, recipeID int) (int, error) {
	const q = `
		query ($where: recipe_images_bool_exp!) {
			recipe_images_aggregate(where: $where) { aggregate { count } }
		}`
	var res struct {
		Agg struct {
			Aggregate struct {
				Count int `json:"count"`
			} `json:"aggregate"`
		} `json:"recipe_images_aggregate"`
	}
	if err := c.query(ctx, q, map[string]interface{}{"where": eq("recipe_id", recipeID)}, &res); err != nil {
		return 0, err
	}
	return res.Agg.Aggregate.Count, nil
}

// ListRecipeImages returns every photo of a recipe.
func (c *Client) ListRecipeImages(ctx context.Context, recipeID int) ([]domain.RecipeImage, error) {
	const q = `
		query ($where: recipe_images_bool_exp!) {
			recipe_images(where: $where, order_by: {id: asc}) { id recipe_id image_url is_featured }
		}`
	var res struct {
		Images []struct {
			ID         int    `json:"id"`
			RecipeID   int    `json:"recipe_id"`
			ImageURL   string `json:"image_url"`
			IsFeatured bool   `json:"is_featured"`
		} `json:"recipe_images"`
	}
	if err := c.query(ctx, q, map[string]interface{}{"where": eq("recipe_id", recipeID)}, &res); err != nil {
		return nil, err
	}
	out := make([]domain.RecipeImage, 0, len(res.Images))
	for _, i := range res.Images {
		out = append(out, domain.RecipeImage{ID: i.ID, RecipeID: i.RecipeID, URL: i.ImageURL, IsFeatured: i.IsFeatured})
	}
	return out, nil
}

// CountPurchases counts the recipe's purchase rows of any status.
func (c *Client) CountPurchases(ctx context.Context, recipeID int) (int, error) {
	const q = `
		query ($where: purchases_bool_exp!) {
			purchases_aggregate(where: $where) { aggregate { count } }
		}`
	var res struct {
		Agg struct {
			Aggregate struct {
				Count int `json:"count"`
			} `json:"aggregate"`
		} `json:"purchases_aggregate"`
	}
	if err := c.query(ctx, q, map[string]interface{}{"where": eq("recipe_id", recipeID)}, &res); err != nil {
		return 0, err
	}
	return res.Agg.Aggregate.Count, nil
}

// DeleteRecipe deletes the recipe row; the database cascades to its steps, ingredients,
// tags, photo rows, likes, bookmarks, ratings and comments.
func (c *Client) DeleteRecipe(ctx context.Context, recipeID int) error {
	const q = `
		mutation ($where: recipes_bool_exp!) {
			delete_recipes(where: $where) { affected_rows }
		}`
	var res struct {
		Delete struct {
			AffectedRows int `json:"affected_rows"`
		} `json:"delete_recipes"`
	}
	if err := c.query(ctx, q, map[string]interface{}{"where": eq("id", recipeID)}, &res); err != nil {
		return fmt.Errorf("deleting recipe: %w", err)
	}
	if res.Delete.AffectedRows == 0 {
		return domain.ErrNotFound
	}
	return nil
}
