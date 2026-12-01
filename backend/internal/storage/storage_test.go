package storage

import (
	"errors"
	"strings"
	"testing"
)

func TestObjectPath(t *testing.T) {
	s := &Storage{bucket: "my-bucket"}
	ok, err := s.ObjectPath("https://storage.googleapis.com/my-bucket/recipes/u1/abc.jpg")
	if err != nil || ok != "recipes/u1/abc.jpg" {
		t.Fatalf("got %q, %v", ok, err)
	}
	for _, bad := range []string{
		"https://storage.googleapis.com/other-bucket/recipes/u1/abc.jpg",
		"https://evil.example/my-bucket/recipes/u1/abc.jpg",
		"https://storage.googleapis.com/my-bucket",
		"https://storage.googleapis.com/my-bucket/",
		"",
		"://bad",
	} {
		if _, err := s.ObjectPath(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestDetectImageType(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n" + strings.Repeat("\x00", 20))
	jpg := []byte("\xff\xd8\xff\xe0" + strings.Repeat("\x00", 20))
	if ct, ext, err := DetectImageType(png); err != nil || ct != "image/png" || ext != ".png" {
		t.Errorf("png: %v %v %v", ct, ext, err)
	}
	if ct, _, err := DetectImageType(jpg); err != nil || ct != "image/jpeg" {
		t.Errorf("jpg: %v %v", ct, err)
	}
	for name, data := range map[string][]byte{
		"html":  []byte("<html><script>alert(1)</script></html>"),
		"svg":   []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script/></svg>`),
		"exe":   []byte("MZ\x90\x00"),
		"empty": nil,
	} {
		if _, _, err := DetectImageType(data); !errors.Is(err, ErrInvalidImage) {
			t.Errorf("%s accepted: %v", name, err)
		}
	}
}
