package chapa

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"food-recipe/internal/domain"
)

var ctx = context.Background()

type fakeChapa struct {
	srv        *httptest.Server
	initBody   map[string]interface{}
	authHeader string
	verify     func(ref string) (int, map[string]interface{})
}

func newFake(t *testing.T) (*Client, *fakeChapa) {
	f := &fakeChapa{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.authHeader = r.Header.Get("Authorization")
		switch {
		case r.URL.Path == "/transaction/initialize":
			json.NewDecoder(r.Body).Decode(&f.initBody)
			json.NewEncoder(w).Encode(map[string]interface{}{"status": "success", "data": map[string]string{"checkout_url": "https://chapa.test/pay/x"}})
		case strings.HasPrefix(r.URL.Path, "/transaction/verify/"):
			code, body := f.verify(strings.TrimPrefix(r.URL.Path, "/transaction/verify/"))
			w.WriteHeader(code)
			json.NewEncoder(w).Encode(body)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(f.srv.Close)
	return New(Config{SecretKey: "sk", WebhookSecret: "whsec", BaseURL: f.srv.URL}), f
}

func reply(status string, amount interface{}, curr string) func(string) (int, map[string]interface{}) {
	return func(string) (int, map[string]interface{}) {
		return 200, map[string]interface{}{"status": "success", "data": map[string]interface{}{"status": status, "amount": amount, "currency": curr}}
	}
}

func TestInitialize(t *testing.T) {
	c, f := newFake(t)
	url, err := c.Initialize(ctx, domain.Checkout{Amount: "150.00", Currency: "ETB", Email: "b@x.co", FirstName: "B", TxRef: "bp-1", ReturnURL: "https://x.test/done"})
	if err != nil || url != "https://chapa.test/pay/x" {
		t.Fatalf("%q %v", url, err)
	}
	if f.authHeader != "Bearer sk" {
		t.Fatalf("auth header %q", f.authHeader)
	}
	for k, want := range map[string]string{"amount": "150.00", "currency": "ETB", "email": "b@x.co", "tx_ref": "bp-1", "return_url": "https://x.test/done"} {
		if f.initBody[k] != want {
			t.Errorf("%s = %v, want %s", k, f.initBody[k], want)
		}
	}
}

func TestInitializeFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		w.Write([]byte(`{"status":"failed","message":"bad key"}`))
	}))
	defer srv.Close()
	if _, err := New(Config{BaseURL: srv.URL}).Initialize(ctx, domain.Checkout{}); err == nil {
		t.Fatal("failure must surface")
	}
}

func TestVerifyMapsStatusAndAmount(t *testing.T) {
	c, f := newFake(t)
	for _, tc := range []struct {
		chapa  string
		amt    interface{}
		want   domain.TransactionStatus
		amount string
	}{
		{"success", "150.00", domain.TransactionPaid, "150.00"},
		{"success", 150.5, domain.TransactionPaid, "150.5"}, // numbers as well as strings
		{"failed", "1", domain.TransactionFailed, "1"},
		{"cancelled", "1", domain.TransactionFailed, "1"},
		{"pending", "1", domain.TransactionPending, "1"},
		{"something-new", "1", domain.TransactionPending, "1"}, // unknown never counts as paid
	} {
		f.verify = reply(tc.chapa, tc.amt, "ETB")
		tx, err := c.Verify(ctx, "bp-1")
		if err != nil || tx.Status != tc.want || tx.Amount != tc.amount || tx.Currency != "ETB" {
			t.Errorf("%s: %+v %v", tc.chapa, tx, err)
		}
	}
}

func TestVerifyUnknownReferenceIsAnError(t *testing.T) {
	c, f := newFake(t)
	f.verify = func(string) (int, map[string]interface{}) {
		return 400, map[string]interface{}{"status": "failed", "message": "Transaction not found"}
	}
	if _, err := c.Verify(ctx, "bp-nope"); err == nil {
		t.Fatal("an unknown reference must never read as success")
	}
}

func sign(secret string, body []byte) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

func TestVerifySignature(t *testing.T) {
	c := New(Config{WebhookSecret: "whsec"})
	body := []byte(`{"tx_ref":"bp-1"}`)

	h := http.Header{}
	h.Set("X-Chapa-Signature", sign("whsec", body))
	if !c.VerifySignature(body, h) {
		t.Fatal("valid signature rejected")
	}
	h = http.Header{}
	h.Set("Chapa-Signature", sign("whsec", body))
	if !c.VerifySignature(body, h) {
		t.Fatal("valid Chapa-Signature rejected")
	}

	bad := http.Header{}
	bad.Set("X-Chapa-Signature", sign("other", body))
	if c.VerifySignature(body, bad) {
		t.Fatal("wrong secret accepted")
	}
	if c.VerifySignature([]byte(`{"tx_ref":"bp-2"}`), h) {
		t.Fatal("tampered body accepted")
	}
	if c.VerifySignature(body, http.Header{}) {
		t.Fatal("missing header accepted")
	}

	empty := http.Header{}
	empty.Set("X-Chapa-Signature", sign("", body))
	if New(Config{}).VerifySignature(body, empty) {
		t.Fatal("empty secret must reject everything")
	}
}
