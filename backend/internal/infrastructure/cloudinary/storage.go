// Package cloudinary stores images in Cloudinary (https://cloudinary.com) through its
// signed upload API. It is a plain object store: deciding what may be stored is the
// caller's job (see service/recipe).
//
// Requests are signed with the account's API secret, so the secret never leaves the
// server and the browser never uploads to Cloudinary directly.
package cloudinary

import (
	"context"
	"crypto/sha1" //nolint:gosec // Cloudinary's documented default signature scheme; not used for integrity of our own data.
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	defaultAPIBase = "https://api.cloudinary.com/v1_1"
	deliveryHost   = "res.cloudinary.com"
	opTimeout      = 60 * time.Second
)

// Config identifies the Cloudinary account.
type Config struct {
	CloudName string
	APIKey    string
	APISecret string
	// APIBase overrides the API endpoint (tests). Defaults to Cloudinary's.
	APIBase string
}

type Storage struct {
	cfg  Config
	http *http.Client
	now  func() time.Time
}

func New(cfg Config) (*Storage, error) {
	if cfg.CloudName == "" || cfg.APIKey == "" || cfg.APISecret == "" {
		return nil, errors.New("cloudinary: cloud name, API key and API secret are required")
	}
	if cfg.APIBase == "" {
		cfg.APIBase = defaultAPIBase
	}
	return &Storage{cfg: cfg, http: &http.Client{Timeout: opTimeout}, now: time.Now}, nil
}

// sign implements Cloudinary's signature: the request parameters (except file, api_key,
// resource_type and cloud_name) sorted by name, joined as k=v with "&", the API secret
// appended, then SHA-1 hashed and hex encoded.
func (s *Storage) sign(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + "=" + params[k]
	}
	sum := sha1.Sum([]byte(strings.Join(parts, "&") + s.cfg.APISecret)) //nolint:gosec // see import comment
	return hex.EncodeToString(sum[:])
}

func (s *Storage) signedParams(extra map[string]string) map[string]string {
	params := map[string]string{"timestamp": strconv.FormatInt(s.now().Unix(), 10)}
	for k, v := range extra {
		params[k] = v
	}
	signature := s.sign(params)
	params["api_key"] = s.cfg.APIKey
	params["signature"] = signature
	return params
}

type apiResponse struct {
	SecureURL string `json:"secure_url"`
	Result    string `json:"result"`
	Error     *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Put streams r to Cloudinary as the image called name (the extension is dropped: it is
// Cloudinary that decides the delivered format) and returns its public HTTPS URL. If r
// fails part-way (for example because the caller's size limit was exceeded) the request
// is aborted, nothing is stored, and the read error is returned.
func (s *Storage) Put(ctx context.Context, name, _ string, r io.Reader) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()

	publicID := strings.TrimSuffix(name, path.Ext(name))
	params := s.signedParams(map[string]string{"public_id": publicID})

	// Stream the multipart body through a pipe so a 5 MB image is never held in memory twice.
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	srcErr := make(chan error, 1)
	go func() {
		err := func() error {
			for k, v := range params {
				if err := mw.WriteField(k, v); err != nil {
					return err
				}
			}
			fw, err := mw.CreateFormFile("file", "upload")
			if err != nil {
				return err
			}
			if _, err := io.Copy(fw, r); err != nil {
				return err // the caller's reader failed: abort the upload
			}
			return mw.Close()
		}()
		srcErr <- err
		pw.CloseWithError(err) // nil closes normally
	}()

	endpoint := fmt.Sprintf("%s/%s/image/upload", s.cfg.APIBase, url.PathEscape(s.cfg.CloudName))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, pr)
	if err != nil {
		pr.Close()
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := s.http.Do(req)
	if err != nil {
		pr.CloseWithError(err)
		if werr := <-srcErr; werr != nil {
			return "", fmt.Errorf("uploading image: %w", werr) // surfaces the caller's error (e.g. file too large)
		}
		return "", fmt.Errorf("uploading image: %w", err)
	}
	defer resp.Body.Close()
	<-srcErr

	var out apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("decoding cloudinary response (status %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || out.SecureURL == "" {
		return "", fmt.Errorf("cloudinary upload failed (status %d): %s", resp.StatusCode, apiMessage(out))
	}
	return out.SecureURL, nil
}

// Delete removes the image behind a URL returned by Put. A URL that is not one of this
// account's images is rejected, so a value from the database can never delete anything else.
func (s *Storage) Delete(ctx context.Context, imageURL string) error {
	publicID, err := s.publicID(imageURL)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()

	params := s.signedParams(map[string]string{"public_id": publicID})
	form := url.Values{}
	for k, v := range params {
		form.Set(k, v)
	}
	endpoint := fmt.Sprintf("%s/%s/image/destroy", s.cfg.APIBase, url.PathEscape(s.cfg.CloudName))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.http.Do(req)
	if err != nil {
		return fmt.Errorf("deleting image: %w", err)
	}
	defer resp.Body.Close()

	var out apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return fmt.Errorf("decoding cloudinary response (status %d): %w", resp.StatusCode, err)
	}
	// "not found" is fine: the image is already gone, which is what the caller wanted.
	if resp.StatusCode != http.StatusOK || (out.Result != "ok" && out.Result != "not found") {
		return fmt.Errorf("cloudinary delete failed (status %d): %s", resp.StatusCode, apiMessage(out))
	}
	return nil
}

// publicID extracts the public id from a delivery URL of the form
//
//	https://res.cloudinary.com/<cloud>/image/upload/[v<version>/]<public id>.<ext>
func (s *Storage) publicID(imageURL string) (string, error) {
	u, err := url.Parse(imageURL)
	if err != nil {
		return "", err
	}
	prefix := "/" + s.cfg.CloudName + "/image/upload/"
	if u.Scheme != "https" || u.Host != deliveryHost || !strings.HasPrefix(u.Path, prefix) {
		return "", errors.New("url does not belong to the configured Cloudinary account")
	}
	rest := strings.TrimPrefix(u.Path, prefix)
	// Drop the version segment ("v1700000000/").
	if first, after, ok := strings.Cut(rest, "/"); ok && len(first) > 1 && first[0] == 'v' && isDigits(first[1:]) {
		rest = after
	}
	rest = strings.TrimSuffix(rest, path.Ext(rest))
	if rest == "" || strings.Contains(rest, "..") {
		return "", errors.New("url has no image id")
	}
	return rest, nil
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func apiMessage(r apiResponse) string {
	if r.Error != nil {
		return r.Error.Message
	}
	return r.Result
}
