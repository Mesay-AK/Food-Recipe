// Package recipe implements creating recipes with images and managing those images:
// validation, ownership rules and cleanup of stored files.
package recipe

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"food-recipe/internal/domain"
	"food-recipe/internal/pkg/secret"
)

const (
	MaxImagesPerRecipe = 10
	MaxImageBytes      = 5 << 20
	maxTitleLen        = 150
	maxDescriptionLen  = 5000
	cleanupTimeout     = 30 * time.Second
)

var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// Store is the persistence the service needs.
type Store interface {
	// InsertRecipeWithImages stores the recipe and its images atomically and returns
	// them with their generated ids.
	InsertRecipeWithImages(ctx context.Context, r domain.Recipe) (domain.Recipe, error)
	GetRecipe(ctx context.Context, recipeID int) (domain.Recipe, error)
	// GetRecipeImageWithOwner returns an image and the id of the owner of its recipe.
	GetRecipeImageWithOwner(ctx context.Context, imageID int) (domain.RecipeImage, string, error)
	UpdateFeaturedImage(ctx context.Context, recipeID, imageID int) error
	DeleteRecipeImage(ctx context.Context, imageID int) error
	InsertRecipeImage(ctx context.Context, recipeID int, imageURL string, featured bool) (domain.RecipeImage, error)
	CountRecipeImages(ctx context.Context, recipeID int) (int, error)
}

// Objects is the image store.
type Objects interface {
	// Put streams r into a new object and returns its public URL. If r returns an
	// error part-way, nothing is stored and that error is returned.
	Put(ctx context.Context, name, contentType string, r io.Reader) (url string, err error)
	// Delete removes the object behind a URL returned by Put.
	Delete(ctx context.Context, url string) error
}

// Upload is one image to attach to a recipe. The caller owns Content and closes it
// after Create returns.
type Upload struct {
	Content io.Reader
	Size    int64 // size declared by the client; only used for early rejection
}

// CreateInput is a request to publish a recipe. The first image is the featured one.
type CreateInput struct {
	OwnerID     string
	Title       string
	Description string
	Images      []Upload
}

type Service struct {
	store   Store
	objects Objects
}

func NewService(store Store, objects Objects) *Service {
	return &Service{store: store, objects: objects}
}

// Create validates and uploads the images and creates the recipe. If anything fails,
// images already uploaded are removed so no orphaned objects are left behind.
func (s *Service) Create(ctx context.Context, in CreateInput) (domain.Recipe, error) {
	title, description := strings.TrimSpace(in.Title), strings.TrimSpace(in.Description)
	switch {
	case title == "" || utf8.RuneCountInString(title) > maxTitleLen:
		return domain.Recipe{}, domain.Invalid("title is required (max %d characters)", maxTitleLen)
	case utf8.RuneCountInString(description) > maxDescriptionLen:
		return domain.Recipe{}, domain.Invalid("description too long (max %d characters)", maxDescriptionLen)
	case len(in.Images) == 0:
		return domain.Recipe{}, domain.Invalid("at least one image is required")
	case len(in.Images) > MaxImagesPerRecipe:
		return domain.Recipe{}, domain.Invalid("at most %d images are allowed", MaxImagesPerRecipe)
	}

	var uploaded []domain.RecipeImage
	cleanup := func() {
		// The request may already be cancelled (that's often why we're here), but the
		// orphaned objects still have to go.
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
		defer cancel()
		for _, img := range uploaded {
			if err := s.objects.Delete(cctx, img.URL); err != nil {
				slog.Error("cleanup of uploaded image failed", "url", img.URL, "error", err)
			}
		}
	}

	for i, up := range in.Images {
		url, err := s.putImage(ctx, in.OwnerID, up)
		if err != nil {
			cleanup()
			return domain.Recipe{}, err
		}
		uploaded = append(uploaded, domain.RecipeImage{URL: url, IsFeatured: i == 0})
	}

	recipe, err := s.store.InsertRecipeWithImages(ctx, domain.Recipe{
		OwnerID: in.OwnerID, Title: title, Description: description, Images: uploaded,
	})
	if err != nil {
		cleanup()
		return domain.Recipe{}, err
	}
	return recipe, nil
}

// AddImage attaches one more photo to an existing recipe on behalf of userID. The first
// photo of a recipe becomes its cover. The file is removed again if the row cannot be saved,
// so a failure never leaves an orphaned upload behind.
func (s *Service) AddImage(ctx context.Context, userID string, recipeID int, up Upload) (domain.RecipeImage, error) {
	recipe, err := s.store.GetRecipe(ctx, recipeID)
	if err != nil {
		return domain.RecipeImage{}, err
	}
	if recipe.OwnerID != userID {
		return domain.RecipeImage{}, domain.ErrForbidden
	}
	count, err := s.store.CountRecipeImages(ctx, recipeID)
	if err != nil {
		return domain.RecipeImage{}, err
	}
	// Checked before uploading so a full recipe does not cost a Cloudinary round trip. Two
	// simultaneous uploads can both pass; one extra photo is harmless.
	if count >= MaxImagesPerRecipe {
		return domain.RecipeImage{}, domain.Invalid("a recipe can have at most %d photos", MaxImagesPerRecipe)
	}

	url, err := s.putImage(ctx, userID, up)
	if err != nil {
		return domain.RecipeImage{}, err
	}
	img, err := s.store.InsertRecipeImage(ctx, recipeID, url, count == 0)
	if err != nil {
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
		defer cancel()
		if derr := s.objects.Delete(cctx, url); derr != nil {
			slog.Error("cleanup of uploaded image failed", "url", url, "error", derr)
		}
		return domain.RecipeImage{}, err
	}
	return img, nil
}

// putImage validates one image and streams it to the object store. The content type is
// sniffed from the bytes (the client-declared type is never trusted) and the object
// name is generated server-side (the client's filename is never used).
func (s *Service) putImage(ctx context.Context, ownerID string, up Upload) (string, error) {
	if up.Size > MaxImageBytes {
		return "", tooLarge()
	}
	head := make([]byte, 512)
	n, err := io.ReadFull(up.Content, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", err
	}
	head = head[:n]
	contentType, ext, err := DetectImageType(head)
	if err != nil {
		return "", err
	}

	id, err := secret.RandomHex(16)
	if err != nil {
		return "", err
	}
	name := fmt.Sprintf("recipes/%s/%s%s", ownerID, id, ext)

	// Stream, never reading more than the limit: the declared size above is only a hint.
	body := &limitedReader{r: io.MultiReader(bytes.NewReader(head), up.Content), left: MaxImageBytes}
	return s.objects.Put(ctx, name, contentType, body)
}

// DetectImageType sniffs the real content type from a file's first bytes and returns
// it with a file extension. Only JPEG, PNG and WebP are accepted.
func DetectImageType(head []byte) (contentType, ext string, err error) {
	contentType = http.DetectContentType(head)
	ext, ok := allowedImageTypes[contentType]
	if !ok {
		return "", "", domain.InvalidImage("only JPEG, PNG and WebP images are allowed")
	}
	return contentType, ext, nil
}

func tooLarge() error {
	return domain.InvalidImage("file exceeds %d MB", MaxImageBytes>>20)
}

// limitedReader fails (rather than silently truncating) once more than `left` bytes
// would be read, so an oversized upload is aborted instead of stored cut short.
type limitedReader struct {
	r    io.Reader
	left int64
}

func (l *limitedReader) Read(p []byte) (int, error) {
	if l.left < 0 {
		return 0, tooLarge()
	}
	// Read one byte beyond the limit so overflow is detected.
	if int64(len(p)) > l.left+1 {
		p = p[:l.left+1]
	}
	n, err := l.r.Read(p)
	l.left -= int64(n)
	if l.left < 0 {
		return 0, tooLarge()
	}
	return n, err
}

// DeleteImage deletes an image of recipeID on behalf of userID. The storage location
// comes from the database, never from the client.
func (s *Service) DeleteImage(ctx context.Context, userID string, recipeID, imageID int) error {
	img, owner, err := s.store.GetRecipeImageWithOwner(ctx, imageID)
	if err != nil {
		return err
	}
	if owner != userID {
		return domain.ErrForbidden
	}
	if img.RecipeID != recipeID {
		return domain.ErrNotFound
	}
	if err := s.objects.Delete(ctx, img.URL); err != nil {
		return err
	}
	return s.store.DeleteRecipeImage(ctx, imageID)
}

// SetFeatured makes imageID the featured image of recipeID, provided userID owns the
// recipe and the image belongs to it.
func (s *Service) SetFeatured(ctx context.Context, userID string, recipeID, imageID int) error {
	recipe, err := s.store.GetRecipe(ctx, recipeID)
	if err != nil {
		return err
	}
	if recipe.OwnerID != userID {
		return domain.ErrForbidden
	}

	img, _, err := s.store.GetRecipeImageWithOwner(ctx, imageID)
	if err != nil {
		return err
	}
	if img.RecipeID != recipeID {
		return domain.ErrNotFound
	}
	return s.store.UpdateFeaturedImage(ctx, recipeID, imageID)
}
