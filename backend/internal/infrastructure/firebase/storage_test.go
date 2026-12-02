package firebase

import "testing"

func TestObjectName(t *testing.T) {
	s := &Storage{bucket: "my-bucket"}
	ok, err := s.objectName("https://storage.googleapis.com/my-bucket/recipes/u1/abc.jpg")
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
		if _, err := s.objectName(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
