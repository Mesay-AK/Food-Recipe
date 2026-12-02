// Package firebase stores objects (recipe images) in Firebase Storage, a GCS bucket.
// It is a plain object store: deciding what may be stored is the caller's job.
package firebase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	fb "firebase.google.com/go/v4"
	fbstorage "firebase.google.com/go/v4/storage"
	"google.golang.org/api/option"
)

const (
	opTimeout  = 60 * time.Second
	publicHost = "storage.googleapis.com"
)

// Config says which bucket to use and how to authenticate.
type Config struct {
	Bucket string
	// CredentialsFile is a service-account key. Empty means application default
	// credentials (e.g. when running on GCP).
	CredentialsFile string
}

type Storage struct {
	client *fbstorage.Client
	bucket string
}

func New(ctx context.Context, cfg Config) (*Storage, error) {
	var opts []option.ClientOption
	if cfg.CredentialsFile != "" {
		opts = append(opts, option.WithCredentialsFile(cfg.CredentialsFile))
	}
	app, err := fb.NewApp(ctx, &fb.Config{StorageBucket: cfg.Bucket}, opts...)
	if err != nil {
		return nil, fmt.Errorf("initializing firebase: %w", err)
	}
	c, err := app.Storage(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating firebase storage client: %w", err)
	}
	return &Storage{client: c, bucket: cfg.Bucket}, nil
}

// Put streams r into the object called name and returns its public URL. If reading r
// fails part-way (for example because the caller's size limit was exceeded) the upload
// is aborted so no partial object is committed, and the read error is returned.
func (s *Storage) Put(ctx context.Context, name, contentType string, r io.Reader) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()

	bucket, err := s.client.Bucket(s.bucket)
	if err != nil {
		return "", fmt.Errorf("getting bucket: %w", err)
	}
	wc := bucket.Object(name).NewWriter(ctx)
	wc.ContentType = contentType
	if _, err := io.Copy(wc, r); err != nil {
		cancel() // abort: nothing is committed unless Close succeeds
		return "", fmt.Errorf("uploading object: %w", err)
	}
	if err := wc.Close(); err != nil {
		return "", fmt.Errorf("finishing upload: %w", err)
	}
	return fmt.Sprintf("https://%s/%s/%s", publicHost, s.bucket, name), nil
}

// Delete removes the object behind a public URL returned by Put.
func (s *Storage) Delete(ctx context.Context, publicURL string) error {
	name, err := s.objectName(publicURL)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()

	bucket, err := s.client.Bucket(s.bucket)
	if err != nil {
		return fmt.Errorf("getting bucket: %w", err)
	}
	if err := bucket.Object(name).Delete(ctx); err != nil {
		return fmt.Errorf("deleting object: %w", err)
	}
	return nil
}

// objectName extracts the object name from a public URL of the form
// https://storage.googleapis.com/<bucket>/<name>, rejecting anything that doesn't
// belong to this bucket (so a URL from the database can never delete foreign objects).
func (s *Storage) objectName(publicURL string) (string, error) {
	u, err := url.Parse(publicURL)
	if err != nil {
		return "", err
	}
	prefix := "/" + s.bucket + "/"
	if u.Host != publicHost || !strings.HasPrefix(u.Path, prefix) || len(u.Path) == len(prefix) {
		return "", errors.New("url does not belong to the configured bucket")
	}
	return strings.TrimPrefix(u.Path, prefix), nil
}
