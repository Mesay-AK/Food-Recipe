package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"food-recipe/internal/database"
	"food-recipe/internal/middleware"
	"food-recipe/internal/recipes"
	"food-recipe/internal/storage"

	"github.com/gin-gonic/gin"
)

func (s *Server) createRecipe(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)

	// Cap the total request size: images * max size, plus headroom for form fields.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, recipes.MaxImagesPerRecipe*storage.MaxImageBytes+1<<20)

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

	ctx := c.Request.Context()
	recipe, err := s.deps.Recipes.Create(ctx, userID, c.PostForm("title"), c.PostForm("description"), files)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{"recipe": recipe})
	case errors.Is(err, recipes.ErrInvalidInput), errors.Is(err, storage.ErrInvalidImage):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		slog.ErrorContext(ctx, "create recipe failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create recipe"})
	}
}

func (s *Server) updateFeaturedImage(c *gin.Context) {
	recipeID, err := strconv.Atoi(c.Param("recipe_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid recipe ID"})
		return
	}
	imageID, err := strconv.Atoi(c.Param("new_featured_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid image ID"})
		return
	}

	err = s.deps.Recipes.SetFeatured(c.Request.Context(), c.GetString(middleware.CtxUserID), recipeID, imageID)
	if respondOwnershipError(c, err, "Failed to update featured image") {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Featured image updated successfully"})
}

func (s *Server) deleteRecipeImage(c *gin.Context) {
	imageID, err := strconv.Atoi(c.Param("image_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid image ID"})
		return
	}

	err = s.deps.Recipes.DeleteImage(c.Request.Context(), c.GetString(middleware.CtxUserID), imageID)
	if respondOwnershipError(c, err, "Failed to delete image") {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Image deleted successfully"})
}

// respondOwnershipError writes the response for a failed ownership-checked operation
// and reports whether it did. Forbidden and not-found don't leak internals.
func respondOwnershipError(c *gin.Context, err error, fallback string) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, recipes.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "You do not own this resource"})
	case errors.Is(err, database.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
	default:
		slog.ErrorContext(c.Request.Context(), fallback, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": fallback})
	}
	return true
}
