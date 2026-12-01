// Package recipes implements creating recipes with images and managing those images.
package recipes

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"strings"
	"time"
	"unicode/utf8"

	"food-recipe/internal/database"
	"food-recipe/internal/models"
)

const (
	MaxImagesPerRecipe = 10
	maxTitleLen        = 150
	maxDescriptionLen  = 5000
	cleanupTimeout     = 30 * time.Second
)

var (
	// ErrInvalidInput marks problems caused by the request (as opposed to server faults).
	ErrInvalidInput = errors.New("invalid input")
	ErrForbidden    = errors.New("forbidden")
)

// Store is the persistence the service needs. *database.Client satisfies it.
type Store interface {
	InsertRecipeWithImages(ctx context.Context, userID, title, description string, images []models.RecipeImage) (map[string]interface{}, error)
	GetRecipeImageWithOwner(ctx context.Context, imageID int) (database.RecipeImageInfo, error)
	GetRecipeOwner(ctx context.Context, recipeID int) (string, error)
	UpdateFeaturedImage(ctx context.Context, recipeID, newFeaturedID int) error
	DeleteRecipeImage(ctx context.Context, imageID int) error
}

// Objects is the image store. *storage.Storage satisfies it.
type Objects interface {
	Upload(ctx context.Context, file io.Reader, size int64, userID string) (url string, err error)
	Delete(ctx context.Context, objectPath string) error
	ObjectPath(imageURL string) (string, error)
}

type Service struct {
	store   Store
	objects Objects
}

func NewService(store Store, objects Objects) *Service {
	return &Service{store: store, objects: objects}
}

// Create uploads the images and creates the recipe. If anything fails, images already
// uploaded are removed so no orphaned objects are left behind.
func (s *Service) Create(ctx context.Context, userID, title, description string, files []*multipart.FileHeader) (map[string]interface{}, error) {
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
		// The request may already be cancelled (that's often why we're here), but the
		// orphaned objects still have to go.
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
		defer cancel()
		for _, img := range uploaded {
			path, err := s.objects.ObjectPath(img.ImageURL)
			if err != nil {
				continue
			}
			if err := s.objects.Delete(cctx, path); err != nil {
				slog.Error("cleanup of uploaded image failed", "url", img.ImageURL, "error", err)
			}
		}
	}

	for i, fh := range files {
		imageURL, err := s.uploadOne(ctx, fh, userID)
		if err != nil {
			cleanup()
			return nil, err
		}
		uploaded = append(uploaded, models.RecipeImage{ImageURL: imageURL, IsFeatured: i == 0})
	}

	recipe, err := s.store.InsertRecipeWithImages(ctx, userID, title, description, uploaded)
	if err != nil {
		cleanup()
		return nil, err
	}
	return recipe, nil
}

func (s *Service) uploadOne(ctx context.Context, fh *multipart.FileHeader, userID string) (string, error) {
	file, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()
	return s.objects.Upload(ctx, file, fh.Size, userID)
}

// DeleteImage deletes an image on behalf of userID. The storage path comes from the
// database, never from the client.
func (s *Service) DeleteImage(ctx context.Context, userID string, imageID int) error {
	img, err := s.store.GetRecipeImageWithOwner(ctx, imageID)
	if err != nil {
		return err
	}
	if img.OwnerID != userID {
		return ErrForbidden
	}

	path, err := s.objects.ObjectPath(img.ImageURL)
	if err != nil {
		return err
	}
	if err := s.objects.Delete(ctx, path); err != nil {
		return err
	}
	return s.store.DeleteRecipeImage(ctx, imageID)
}

// SetFeatured makes imageID the featured image of recipeID, provided userID owns the
// recipe and the image belongs to it.
func (s *Service) SetFeatured(ctx context.Context, userID string, recipeID, imageID int) error {
	owner, err := s.store.GetRecipeOwner(ctx, recipeID)
	if err != nil {
		return err
	}
	if owner != userID {
		return ErrForbidden
	}

	img, err := s.store.GetRecipeImageWithOwner(ctx, imageID)
	if err != nil {
		return err
	}
	if img.RecipeID != recipeID {
		return database.ErrNotFound
	}
	return s.store.UpdateFeaturedImage(ctx, recipeID, imageID)
}
