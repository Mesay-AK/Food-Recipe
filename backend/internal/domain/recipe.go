package domain

// Recipe is a published recipe. Price is a decimal string; empty or "0" means free.
// Images is only populated by operations that return it (creation).
type Recipe struct {
	ID          int
	OwnerID     string
	Title       string
	Description string
	Price       string
	Images      []RecipeImage
}

// RecipeImage is one stored photo. URL is the public location of the object.
type RecipeImage struct {
	ID         int
	RecipeID   int
	URL        string
	IsFeatured bool
}
