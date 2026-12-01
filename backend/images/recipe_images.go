package images

import (
	"errors"
	"fmt"
	"food-recipe/database"
	"food-recipe/handler"
	"food-recipe/models"
	"log"
	"mime/multipart"
	"net/url"
	"strings"
	"unicode/utf8"
)

var ErrForbidden = errors.New("forbidden")

const (
	MaxImagesPerRecipe = 10
	maxTitleLen        = 150
	maxDescriptionLen  = 5000
)

// ErrInvalidInput marks problems caused by the request (as opposed to server faults).
var ErrInvalidInput = errors.New("invalid input")

// InsertRecipe uploads the images and creates the recipe. If anything fails, images
// already uploaded are removed so no orphaned objects are left behind.
func InsertRecipe(userID, title, description string, files []*multipart.FileHeader) (map[string]interface{}, error) {
	title, description = strings.TrimSpace(title), strings.TrimSpace(description)
	switch {
	case title == "" || utf8.RuneCountInString(title) > maxTitleLen:
		return nil, fmt.Errorf("%w: title is required (max %d characters)", ErrInvalidInput, maxTitleLen)
	case utf8.RuneCountInString(description) > maxDescriptionLen:
		return nil, fmt.Errorf("%w: description too long (max %d characters)", ErrInvalidInput, maxDescriptionLen)
	case len(files) == 0:
		return nil, fmt.Errorf("%w: at least one image is required", ErrInvalidInput)
	case len(files) > MaxImagesPerRecipe:
		return nil, fmt.Errorf("%w: at most %d images are allowed", ErrInvalidInput, MaxImagesPerRecipe)
	}

	var uploaded []models.RecipeImage
	cleanup := func() {
		for _, img := range uploaded {
			if path, err := ObjectPathFromURL(img.ImageURL); err == nil {
				if err := handler.DeleteImage(path); err != nil {
					log.Printf("cleanup of %s failed: %v", img.ImageURL, err)
				}
			}
		}
	}

	for i, fh := range files {
		imageURL, err := uploadOne(fh, userID)
		if err != nil {
			cleanup()
			return nil, err
		}
		uploaded = append(uploaded, models.RecipeImage{ImageURL: imageURL, IsFeatured: i == 0})
	}

	recipe, err := database.InsertRecipeWithImages(userID, title, description, uploaded)
	if err != nil {
		cleanup()
		return nil, err
	}
	return recipe, nil
}

func uploadOne(fh *multipart.FileHeader, userID string) (string, error) {
	file, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()
	return handler.UploadImage(file, fh, userID)
}

// ObjectPathFromURL extracts the bucket object path from a public storage URL
// of the form https://storage.googleapis.com/<bucket>/<object path>.
func ObjectPathFromURL(imageURL string) (string, error) {
	u, err := url.Parse(imageURL)
	if err != nil {
		return "", err
	}
	prefix := "/" + handler.BucketName + "/"
	if u.Host != "storage.googleapis.com" || !strings.HasPrefix(u.Path, prefix) {
		return "", errors.New("image url does not belong to the configured bucket")
	}
	return strings.TrimPrefix(u.Path, prefix), nil
}

// DeleteRecipeImage deletes an image on behalf of userID. The storage path comes
// from the database, never from the client.
func DeleteRecipeImage(userID string, imageID int) error {
	img, err := database.GetRecipeImageWithOwner(imageID)
	if err != nil {
		return err
	}
	if img.OwnerID != userID {
		return ErrForbidden
	}

	imagePath, err := ObjectPathFromURL(img.ImageURL)
	if err != nil {
		return err
	}
	if err := handler.DeleteImage(imagePath); err != nil {
		return err
	}
	return database.DeleteRecipeImage(imageID)
}

// UpdateFeaturedImage makes newFeaturedID the featured image of recipeID, provided
// userID owns the recipe and the image belongs to it.
func UpdateFeaturedImage(userID string, recipeID, newFeaturedID int) error {
	owner, err := database.GetRecipeOwner(recipeID)
	if err != nil {
		return err
	}
	if owner != userID {
		return ErrForbidden
	}

	img, err := database.GetRecipeImageWithOwner(newFeaturedID)
	if err != nil {
		return err
	}
	if img.RecipeID != recipeID {
		return database.ErrNotFound
	}
	return database.UpdateFeaturedImage(recipeID, newFeaturedID)
}
