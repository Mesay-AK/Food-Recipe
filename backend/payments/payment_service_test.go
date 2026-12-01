package payments

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"testing"

	"food-recipe/config"
)

func sign(secret string, body []byte) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

func TestVerifyWebhookSignature(t *testing.T) {
	Configure(&config.Config{ChapaWebhookSecret: "whsec"})
	body := []byte(`{"tx_ref":"bp-1"}`)

	h := http.Header{}
	h.Set("X-Chapa-Signature", sign("whsec", body))
	if !VerifyWebhookSignature(body, h) {
		t.Fatal("valid signature rejected")
	}
	h = http.Header{}
	h.Set("Chapa-Signature", sign("whsec", body))
	if !VerifyWebhookSignature(body, h) {
		t.Fatal("valid Chapa-Signature rejected")
	}

	bad := http.Header{}
	bad.Set("X-Chapa-Signature", sign("other", body))
	if VerifyWebhookSignature(body, bad) {
		t.Fatal("wrong secret accepted")
	}
	if VerifyWebhookSignature([]byte(`{"tx_ref":"bp-2"}`), h) {
		t.Fatal("tampered body accepted")
	}
	if VerifyWebhookSignature(body, http.Header{}) {
		t.Fatal("missing header accepted")
	}

	Configure(&config.Config{})
	empty := http.Header{}
	empty.Set("X-Chapa-Signature", sign("", body))
	if VerifyWebhookSignature(body, empty) {
		t.Fatal("empty secret must reject everything")
	}
}

func TestAmountsEqual(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"100", "100.00", true},
		{"100.50", "100.5", true},
		{"99.99", "100.00", false},
		{"abc", "100", false},
		{"", "", false},
	}
	for _, c := range cases {
		if got := amountsEqual(c.a, c.b); got != c.want {
			t.Errorf("amountsEqual(%q,%q)=%v want %v", c.a, c.b, got, c.want)
		}
	}
}
