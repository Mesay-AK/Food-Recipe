package handler

import (
	"errors"
	"strings"
	"testing"

	"food-recipe/config"
)

func TestSendEmailRejectsHeaderInjection(t *testing.T) {
	Configure(&config.Config{EmailAddress: "me@x.co", SMTPHost: "127.0.0.1", SMTPPort: "1"})
	bad := []struct{ to, subject string }{
		{"a@b.co\r\nBcc: evil@x.co", "hi"},
		{"a@b.co", "hi\r\nBcc: evil@x.co"},
		{"not-an-address", "hi"},
	}
	for _, c := range bad {
		err := SendEmail(c.to, c.subject, "body")
		if err == nil || strings.Contains(err.Error(), "sending email") {
			t.Errorf("SendEmail(%q,%q) should be rejected before any network use, got %v", c.to, c.subject, err)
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

func TestHashTokenAndRandom(t *testing.T) {
	if HashToken("abc") == "abc" || HashToken("abc") != HashToken("abc") || HashToken("abc") == HashToken("abd") {
		t.Fatal("HashToken misbehaves")
	}
	a, _ := RandomHex(16)
	b, _ := RandomHex(16)
	if len(a) != 32 || a == b {
		t.Fatal("RandomHex misbehaves")
	}
}
