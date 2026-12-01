// Package storage stores recipe images in Firebase Storage (a GCS bucket).
package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"food-recipe/internal/token"

	firebase "firebase.google.com/go/v4"
	fbstorage "firebase.google.com/go/v4/storage"
)

const (
	MaxImageBytes = 5 << 20
	opTimeout     = 60 * time.Second
	publicHost    = "storage.googleapis.com"
)

// ErrInvalidImage marks problems caused by the uploaded file (bad type, too big).
var ErrInvalidImage = errors.New("invalid image")

var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

type Storage struct {
	client *fbstorage.Client
	bucket string
}

func New(ctx context.Context, app *firebase.App, bucket string) (*Storage, error) {
	c, err := app.Storage(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating firebase storage client: %w", err)
	}
	return &Storage{client: c, bucket: bucket}, nil
}

// DetectImageType sniffs the real content type from the file's first bytes (the
// client-declared type is never trusted) and returns it with a file extension.
func DetectImageType(head []byte) (contentType, ext string, err error) {
	contentType = http.DetectContentType(head)
	ext, ok := allowedImageTypes[contentType]
	if !ok {
		return "", "", fmt.Errorf("%w: only JPEG, PNG and WebP images are allowed", ErrInvalidImage)
	}
	return contentType, ext, nil
}

// Upload validates and streams one image to storage and returns its public URL. The
// object name is generated server-side; the client's filename is never used. size is
// the size declared by the client and is only an early rejection: the stream itself
// is limited too.
func (s *Storage) Upload(ctx context.Context, file io.Reader, size int64, userID string) (string, error) {
	if size > MaxImageBytes {
		return "", fmt.Errorf("%w: file exceeds %d MB", ErrInvalidImage, MaxImageBytes>>20)
	}

	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", err
	}
	head = head[:n]
	contentType, ext, err := DetectImageType(head)
	if err != nil {
		return "", err
	}

	id, err := token.RandomHex(16)
	if err != nil {
		return "", err
	}
	objectName := fmt.Sprintf("recipes/%s/%s%s", userID, id, ext)

	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()

	bucket, err := s.client.Bucket(s.bucket)
	if err != nil {
		return "", fmt.Errorf("getting bucket: %w", err)
	}
	wc := bucket.Object(objectName).NewWriter(ctx)
	wc.ContentType = contentType

	// Stream to storage, never reading more than the limit (+1 to detect overflow).
	src := &io.LimitedReader{R: io.MultiReader(bytes.NewReader(head), file), N: MaxImageBytes + 1}
	written, err := io.Copy(wc, src)
	if err != nil {
		cancel() // abort the upload so no partial object is committed
		return "", fmt.Errorf("uploading image: %w", err)
	}
	if written > MaxImageBytes {
		cancel()
		return "", fmt.Errorf("%w: file exceeds %d MB", ErrInvalidImage, MaxImageBytes>>20)
	}
	if err := wc.Close(); err != nil {
		return "", fmt.Errorf("finishing upload: %w", err)
	}

	return fmt.Sprintf("https://%s/%s/%s", publicHost, s.bucket, objectName), nil
}

func (s *Storage) Delete(ctx context.Context, objectPath string) error {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()

	bucket, err := s.client.Bucket(s.bucket)
	if err != nil {
		return fmt.Errorf("getting bucket: %w", err)
	}
	if err := bucket.Object(objectPath).Delete(ctx); err != nil {
		return fmt.Errorf("deleting image: %w", err)
	}
	return nil
}

// ObjectPath extracts the bucket object path from a public URL of the form
// https://storage.googleapis.com/<bucket>/<object path>, rejecting anything that
// doesn't belong to this bucket.
func (s *Storage) ObjectPath(imageURL string) (string, error) {
	u, err := url.Parse(imageURL)
	if err != nil {
		return "", err
	}
	prefix := "/" + s.bucket + "/"
	if u.Host != publicHost || !strings.HasPrefix(u.Path, prefix) || len(u.Path) == len(prefix) {
		return "", errors.New("image url does not belong to the configured bucket")
	}
	return strings.TrimPrefix(u.Path, prefix), nil
}
