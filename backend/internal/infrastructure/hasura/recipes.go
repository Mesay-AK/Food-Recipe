package hasura

import (
	"context"
	"fmt"

	"food-recipe/internal/domain"
)

const insertRecipeMutation = `
	mutation ($object: recipes_insert_input!) {
		insert_recipes_one(object: $object) {
			id
			recipe_images { id image_url is_featured }
		}
	}`

// InsertRecipeWithImages inserts a recipe and its images in one Hasura transaction and
// returns the stored recipe with its generated ids. r.ID and the image ids are ignored.
func (c *Client) InsertRecipeWithImages(ctx context.Context, r domain.Recipe) (domain.Recipe, error) {
	images := make([]map[string]interface{}, len(r.Images))
	for i, img := range r.Images {
		images[i] = map[string]interface{}{"image_url": img.URL, "is_featured": img.IsFeatured}
	}
	vars := map[string]interface{}{"object": map[string]interface{}{
		"user_id":       r.OwnerID,
		"title":         r.Title,
		"description":   r.Description,
		"recipe_images": map[string]interface{}{"data": images},
	}}
	var res struct {
		Recipe struct {
			ID     int `json:"id"`
			Images []struct {
				ID         int    `json:"id"`
				ImageURL   string `json:"image_url"`
				IsFeatured bool   `json:"is_featured"`
			} `json:"recipe_images"`
		} `json:"insert_recipes_one"`
	}
	if err := c.query(ctx, insertRecipeMutation, vars, &res); err != nil {
		return domain.Recipe{}, fmt.Errorf("failed to insert recipe: %w", err)
	}

	out := r
	out.ID = res.Recipe.ID
	out.Images = make([]domain.RecipeImage, len(res.Recipe.Images))
	for i, img := range res.Recipe.Images {
		out.Images[i] = domain.RecipeImage{ID: img.ID, RecipeID: out.ID, URL: img.ImageURL, IsFeatured: img.IsFeatured}
	}
	return out, nil
}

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

// UpdateFeaturedImage marks newFeaturedID as featured and clears the flag on the
// recipe's other images, in a single Hasura transaction. It returns domain.ErrNotFound
// if the image does not belong to the recipe.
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
		return domain.ErrNotFound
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
