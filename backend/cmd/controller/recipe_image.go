package controller

import (
	"errors"
	"food-recipe/database"
	"food-recipe/handler"
	"food-recipe/images"
	"food-recipe/middleware"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func UploadRecipeImage(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	title := c.PostForm("title")
	description := c.PostForm("description")

	// Cap the total request size: images * max size, plus headroom for form fields.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, images.MaxImagesPerRecipe*handler.MaxImageBytes+1<<20)

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form submission"})
		return
	}

	files := form.File["images"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No images uploaded"})
		return
	}

	recipe, err := images.InsertRecipe(userID, title, description, files)
	if err != nil {
		if errors.Is(err, images.ErrInvalidInput) || errors.Is(err, handler.ErrInvalidImage) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		log.Printf("insert recipe: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create recipe"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"recipe": recipe})
}

func UpdateFeaturedImage(c *gin.Context) {
	recipeID, err := strconv.Atoi(c.Param("recipe_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid recipe ID"})
		return
	}

	newFeaturedID, err := strconv.Atoi(c.Param("new_featured_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid image ID"})
		return
	}

	err = images.UpdateFeaturedImage(c.GetString(middleware.CtxUserID), recipeID, newFeaturedID)
	if err != nil {
		respondOwnershipError(c, err, "Failed to update featured image")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Featured image updated successfully"})
}

func DeleteRecipeImage(c *gin.Context) {
	imageID, err := strconv.Atoi(c.Param("image_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid image ID"})
		return
	}

	err = images.DeleteRecipeImage(c.GetString(middleware.CtxUserID), imageID)
	if err != nil {
		respondOwnershipError(c, err, "Failed to delete image")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Image deleted successfully"})
}

// respondOwnershipError maps service errors to HTTP statuses. Forbidden and
// not-found are both reported without leaking internals.
func respondOwnershipError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, images.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "You do not own this resource"})
	case errors.Is(err, database.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
	default:
		log.Printf("%s: %v", fallback, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": fallback})
	}
}
