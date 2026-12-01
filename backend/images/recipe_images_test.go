package images

import (
	"testing"

	"food-recipe/handler"
)

func TestObjectPathFromURL(t *testing.T) {
	handler.BucketName = "my-bucket"
	ok, err := ObjectPathFromURL("https://storage.googleapis.com/my-bucket/recipes/u1/abc.jpg")
	if err != nil || ok != "recipes/u1/abc.jpg" {
		t.Fatalf("got %q, %v", ok, err)
	}
	for _, bad := range []string{
		"https://storage.googleapis.com/other-bucket/recipes/u1/abc.jpg",
		"https://evil.example/my-bucket/recipes/u1/abc.jpg",
		"https://storage.googleapis.com/my-bucket",
		"",
		"://bad",
	} {
		if _, err := ObjectPathFromURL(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
