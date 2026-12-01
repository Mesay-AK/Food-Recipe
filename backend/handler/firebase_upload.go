package handler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	firebase "firebase.google.com/go/v4"
	fbstorage "firebase.google.com/go/v4/storage"
)

const (
	MaxImageBytes = 5 << 20
	uploadTimeout = 60 * time.Second
)

// ErrInvalidImage marks problems caused by the uploaded file (bad type, too big).
var ErrInvalidImage = errors.New("invalid image")

// BucketName is set by InitStorage.
var BucketName string

var storageClient *fbstorage.Client

var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// InitStorage creates the storage client once at startup.
func InitStorage(ctx context.Context, app *firebase.App, bucket string) error {
	c, err := app.Storage(ctx)
	if err != nil {
		return fmt.Errorf("creating firebase storage client: %w", err)
	}
	storageClient = c
	BucketName = bucket
	return nil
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

// UploadImage validates and streams one image to storage and returns its public URL.
// The object name is generated server-side; the client's filename is ignored.
func UploadImage(file multipart.File, fileHeader *multipart.FileHeader, userID string) (string, error) {
	if storageClient == nil {
		return "", errors.New("storage is not initialised")
	}
	if fileHeader.Size > MaxImageBytes {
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

	id, err := RandomHex(16)
	if err != nil {
		return "", err
	}
	objectName := fmt.Sprintf("recipes/%s/%s%s", userID, id, ext)

	ctx, cancel := context.WithTimeout(context.Background(), uploadTimeout)
	defer cancel()

	bucket, err := storageClient.Bucket(BucketName)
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

	return fmt.Sprintf("https://storage.googleapis.com/%s/%s", BucketName, objectName), nil
}

func DeleteImage(imagePath string) error {
	if storageClient == nil {
		return errors.New("storage is not initialised")
	}
	ctx, cancel := context.WithTimeout(context.Background(), uploadTimeout)
	defer cancel()

	bucket, err := storageClient.Bucket(BucketName)
	if err != nil {
		return fmt.Errorf("getting bucket: %w", err)
	}
	if err := bucket.Object(imagePath).Delete(ctx); err != nil {
		return fmt.Errorf("deleting image: %w", err)
	}
	return nil
}
