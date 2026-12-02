package rest

import (
	"errors"
	"net/http"
	"strconv"

	"food-recipe/internal/domain"
	"food-recipe/internal/service/recipe"
	"food-recipe/internal/transport/rest/middleware"

	"github.com/gin-gonic/gin"
)

type imageResponse struct {
	ID         int    `json:"id"`
	ImageURL   string `json:"image_url"`
	IsFeatured bool   `json:"is_featured"`
}

type recipeResponse struct {
	ID          int             `json:"id"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Images      []imageResponse `json:"images"`
}

func newRecipeResponse(r domain.Recipe) recipeResponse {
	out := recipeResponse{ID: r.ID, Title: r.Title, Description: r.Description, Images: make([]imageResponse, len(r.Images))}
	for i, img := range r.Images {
		out.Images[i] = imageResponse{ID: img.ID, ImageURL: img.URL, IsFeatured: img.IsFeatured}
	}
	return out
}

// createRecipe takes a multipart form: title, description and 1-10 `images` files.
func (s *Server) createRecipe(c *gin.Context) {
	// Cap the total request size: images * max size, plus headroom for form fields.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, recipe.MaxImagesPerRecipe*recipe.MaxImageBytes+1<<20)
	form, err := c.MultipartForm()
	if err != nil {
		fail(c, http.StatusBadRequest, "Invalid form submission")
		return
	}
	headers := form.File["images"]
	if len(headers) == 0 {
		fail(c, http.StatusBadRequest, "No images uploaded")
		return
	}

	// Hand the service plain readers, not multipart types.
	uploads := make([]recipe.Upload, 0, len(headers))
	for _, fh := range headers {
		f, err := fh.Open()
		if err != nil {
			serverError(c, http.StatusInternalServerError, "Failed to create recipe", "opening upload failed", err)
			return
		}
		defer f.Close()
		uploads = append(uploads, recipe.Upload{Content: f, Size: fh.Size})
	}

	created, err := s.deps.Recipes.Create(c.Request.Context(), recipe.CreateInput{
		OwnerID:     c.GetString(middleware.CtxUserID),
		Title:       c.PostForm("title"),
		Description: c.PostForm("description"),
		Images:      uploads,
	})
	switch {
	case err == nil:
		c.JSON(http.StatusCreated, gin.H{"recipe": newRecipeResponse(created)})
	case errors.Is(err, domain.ErrInvalidInput), errors.Is(err, domain.ErrInvalidImage):
		fail(c, http.StatusBadRequest, err.Error())
	default:
		serverError(c, http.StatusInternalServerError, "Failed to create recipe", "create recipe failed", err)
	}
}

func (s *Server) setFeaturedImage(c *gin.Context) {
	recipeID, imageID, ok := idParams(c)
	if !ok {
		return
	}
	err := s.deps.Recipes.SetFeatured(c.Request.Context(), c.GetString(middleware.CtxUserID), recipeID, imageID)
	if respondOwnershipError(c, err, "Failed to update featured image") {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Featured image updated successfully"})
}

func (s *Server) deleteRecipeImage(c *gin.Context) {
	recipeID, imageID, ok := idParams(c)
	if !ok {
		return
	}
	err := s.deps.Recipes.DeleteImage(c.Request.Context(), c.GetString(middleware.CtxUserID), recipeID, imageID)
	if respondOwnershipError(c, err, "Failed to delete image") {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Image deleted successfully"})
}

// idParams reads :recipe_id and :image_id, answering 400 itself when they are bad.
func idParams(c *gin.Context) (recipeID, imageID int, ok bool) {
	recipeID, err := strconv.Atoi(c.Param("recipe_id"))
	if err != nil || recipeID <= 0 {
		fail(c, http.StatusBadRequest, "Invalid recipe ID")
		return 0, 0, false
	}
	imageID, err = strconv.Atoi(c.Param("image_id"))
	if err != nil || imageID <= 0 {
		fail(c, http.StatusBadRequest, "Invalid image ID")
		return 0, 0, false
	}
	return recipeID, imageID, true
}

// respondOwnershipError writes the response for a failed ownership-checked operation
// and reports whether it did. Forbidden and not-found don't leak internals.
func respondOwnershipError(c *gin.Context, err error, fallback string) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, domain.ErrForbidden):
		fail(c, http.StatusForbidden, "You do not own this resource")
	case errors.Is(err, domain.ErrNotFound):
		fail(c, http.StatusNotFound, "Not found")
	default:
		serverError(c, http.StatusInternalServerError, fallback, fallback, err)
	}
	return true
}
