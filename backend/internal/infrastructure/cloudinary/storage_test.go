package cloudinary

import (
	"context"
	"crypto/sha1" //nolint:gosec // matches the production signature scheme
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

var ctx = context.Background()

// fakeCloudinary records what it receives and answers like the real API.
type fakeCloudinary struct {
	srv *httptest.Server
	mu  sync.Mutex

	uploads  []map[string]string // form fields of each upload
	fileBody []byte
	destroys []map[string]string
	status   int
	reply    string
}

func newFake(t *testing.T) (*Storage, *fakeCloudinary) {
	f := &fakeCloudinary{status: 200}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		fields := map[string]string{}
		switch {
		case strings.HasSuffix(r.URL.Path, "/image/upload"):
			mr, err := r.MultipartReader()
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			for {
				part, err := mr.NextPart()
				if err != nil {
					break
				}
				b, _ := io.ReadAll(part)
				if part.FormName() == "file" {
					f.fileBody = b
				} else {
					fields[part.FormName()] = string(b)
				}
			}
			f.uploads = append(f.uploads, fields)
		case strings.HasSuffix(r.URL.Path, "/image/destroy"):
			r.ParseForm()
			for k := range r.PostForm {
				fields[k] = r.PostForm.Get(k)
			}
			f.destroys = append(f.destroys, fields)
		default:
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(f.status)
		w.Write([]byte(f.reply))
	}))
	t.Cleanup(f.srv.Close)
	s, err := New(Config{CloudName: "demo", APIKey: "key123", APISecret: "s3cret", APIBase: f.srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return time.Unix(1700000000, 0) }
	return s, f
}

// signatureFor recomputes the documented Cloudinary signature independently of the code under test.
func signatureFor(stringToSign, secret string) string {
	sum := sha1.Sum([]byte(stringToSign + secret)) //nolint:gosec
	return hex.EncodeToString(sum[:])
}

func TestNewRequiresCredentials(t *testing.T) {
	for _, c := range []Config{{}, {CloudName: "c"}, {CloudName: "c", APIKey: "k"}} {
		if _, err := New(c); err == nil {
			t.Errorf("%+v accepted", c)
		}
	}
}

func TestPutUploadsASignedImage(t *testing.T) {
	s, f := newFake(t)
	f.reply = `{"secure_url":"https://res.cloudinary.com/demo/image/upload/v1/recipes/u1/abc.jpg"}`

	url, err := s.Put(ctx, "recipes/u1/abc.jpg", "image/jpeg", strings.NewReader("IMAGEBYTES"))
	if err != nil || url != "https://res.cloudinary.com/demo/image/upload/v1/recipes/u1/abc.jpg" {
		t.Fatalf("%q %v", url, err)
	}
	up := f.uploads[0]
	if up["public_id"] != "recipes/u1/abc" { // extension dropped: Cloudinary chooses the format
		t.Fatalf("public_id %q", up["public_id"])
	}
	if up["api_key"] != "key123" || up["timestamp"] != "1700000000" {
		t.Fatalf("fields: %v", up)
	}
	if want := signatureFor("public_id=recipes/u1/abc&timestamp=1700000000", "s3cret"); up["signature"] != want {
		t.Fatalf("signature %q, want %q", up["signature"], want)
	}
	if _, leaked := up["api_secret"]; leaked {
		t.Fatal("the API secret must never be sent")
	}
	if string(f.fileBody) != "IMAGEBYTES" {
		t.Fatalf("file body %q", f.fileBody)
	}
}

type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

func TestPutAbortsAndReturnsTheCallersReadError(t *testing.T) {
	s, _ := newFake(t)
	tooBig := errors.New("file exceeds 5 MB")
	body := io.MultiReader(strings.NewReader("partial"), failingReader{tooBig})

	_, err := s.Put(ctx, "recipes/u1/abc.jpg", "image/jpeg", body)
	if !errors.Is(err, tooBig) {
		t.Fatalf("the caller's error must surface (so it becomes a 400): %v", err)
	}
}

func TestPutReportsCloudinaryFailures(t *testing.T) {
	s, f := newFake(t)
	f.status, f.reply = 401, `{"error":{"message":"Invalid Signature"}}`
	if _, err := s.Put(ctx, "a/b.jpg", "image/jpeg", strings.NewReader("x")); err == nil || !strings.Contains(err.Error(), "Invalid Signature") {
		t.Fatalf("%v", err)
	}
	f.status, f.reply = 200, `{"nothing":true}`
	if _, err := s.Put(ctx, "a/b.jpg", "image/jpeg", strings.NewReader("x")); err == nil {
		t.Fatal("a reply without a URL must be an error")
	}
}

func TestDeleteSignsAndSendsThePublicID(t *testing.T) {
	s, f := newFake(t)
	f.reply = `{"result":"ok"}`

	if err := s.Delete(ctx, "https://res.cloudinary.com/demo/image/upload/v1700000000/recipes/u1/abc.jpg"); err != nil {
		t.Fatal(err)
	}
	d := f.destroys[0]
	if d["public_id"] != "recipes/u1/abc" || d["api_key"] != "key123" {
		t.Fatalf("%v", d)
	}
	if want := signatureFor("public_id=recipes/u1/abc&timestamp=1700000000", "s3cret"); d["signature"] != want {
		t.Fatalf("signature %q want %q", d["signature"], want)
	}
}

func TestDeleteTreatsAnAlreadyMissingImageAsDone(t *testing.T) {
	s, f := newFake(t)
	f.reply = `{"result":"not found"}`
	if err := s.Delete(ctx, "https://res.cloudinary.com/demo/image/upload/recipes/u1/abc.jpg"); err != nil {
		t.Fatalf("%v", err)
	}
	f.reply = `{"result":"error"}`
	if err := s.Delete(ctx, "https://res.cloudinary.com/demo/image/upload/recipes/u1/abc.jpg"); err == nil {
		t.Fatal("a real failure must surface")
	}
}

func TestDeleteRefusesForeignURLs(t *testing.T) {
	s, f := newFake(t)
	f.reply = `{"result":"ok"}`
	for _, bad := range []string{
		"https://res.cloudinary.com/other-cloud/image/upload/v1/recipes/u1/abc.jpg",
		"https://evil.example/demo/image/upload/v1/recipes/u1/abc.jpg",
		"http://res.cloudinary.com/demo/image/upload/v1/recipes/u1/abc.jpg", // not https
		"https://res.cloudinary.com/demo/image/upload/v1/",
		"https://res.cloudinary.com/demo/image/upload/v1/../../x.jpg",
		"https://res.cloudinary.com/demo/video/upload/v1/recipes/u1/abc.mp4",
		"",
		"://bad",
	} {
		if err := s.Delete(ctx, bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
	if len(f.destroys) != 0 {
		t.Fatal("a rejected URL must never reach Cloudinary")
	}
}

func TestPublicIDHandlesVersionsAndNesting(t *testing.T) {
	s, _ := newFake(t)
	for url, want := range map[string]string{
		"https://res.cloudinary.com/demo/image/upload/v1/recipes/u1/abc.jpg":           "recipes/u1/abc",
		"https://res.cloudinary.com/demo/image/upload/recipes/u1/abc.png":              "recipes/u1/abc",
		"https://res.cloudinary.com/demo/image/upload/v1700000000/recipes/u1/a.b.webp": "recipes/u1/a.b",
		"https://res.cloudinary.com/demo/image/upload/vintage/photo.jpg":               "vintage/photo", // "vintage" is a folder, not a version
	} {
		if got, err := s.publicID(url); err != nil || got != want {
			t.Errorf("%s: %q %v, want %q", url, got, err, want)
		}
	}
}
