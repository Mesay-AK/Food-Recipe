package rest

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"food-recipe/internal/infrastructure/chapa"
	"food-recipe/internal/infrastructure/jwt"
	"food-recipe/internal/service/auth"
	"food-recipe/internal/service/notification"
	"food-recipe/internal/service/payment"
	"food-recipe/internal/service/recipe"
	"food-recipe/internal/testutil"

	"github.com/gin-gonic/gin"
)

// These tests drive the real router, real services, real JWTs, bcrypt and HMAC
// signatures. Only the outermost edges are fake: the database (in memory), Chapa, the
// mail server and the object store.

const v1 = APIPrefix

const (
	chapaWebhookSecret = "chapa-webhook-secret"
	hasuraHookSecret   = "0123456789-hasura-hook-secret-0123456789"
)

// ---- fakes ----

// fakeChapa implements initialize and verify; tests choose what verify reports.
type fakeChapa struct {
	srv        *httptest.Server
	mu         sync.Mutex
	status     string // what verify reports
	amount     string
	currency   string
	verifyHits int
}

func newFakeChapa(t *testing.T) *fakeChapa {
	f := &fakeChapa{status: "pending", currency: "ETB"}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		switch {
		case r.URL.Path == "/transaction/initialize":
			var body map[string]interface{}
			json.NewDecoder(r.Body).Decode(&body)
			f.amount = fmt.Sprint(body["amount"])
			json.NewEncoder(w).Encode(map[string]interface{}{"status": "success", "data": map[string]string{"checkout_url": "https://chapa.test/pay/" + body["tx_ref"].(string)}})
		case strings.HasPrefix(r.URL.Path, "/transaction/verify/"):
			f.verifyHits++
			json.NewEncoder(w).Encode(map[string]interface{}{"status": "success", "data": map[string]interface{}{
				"tx_ref": strings.TrimPrefix(r.URL.Path, "/transaction/verify/"), "status": f.status, "amount": f.amount, "currency": f.currency,
			}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(f.srv.Close)
	return f
}

// ---- harness ----

type harness struct {
	t       *testing.T
	router  http.Handler
	db      *testutil.MemDB
	mail    *testutil.FakeMailer
	objects *testutil.FakeObjects
	chapa   *fakeChapa
	nextIP  int
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	gin.SetMode(gin.TestMode)
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	db, mail := testutil.NewMemDB(), &testutil.FakeMailer{}
	objects := testutil.NewFakeObjects()
	fakeChapa := newFakeChapa(t)

	tokens, err := jwt.NewManager(strings.Repeat("a", 32), strings.Repeat("b", 32))
	if err != nil {
		t.Fatal(err)
	}
	authSvc, err := auth.NewService(db, tokens, mail, auth.WithBcryptCost(bcrypt.MinCost))
	if err != nil {
		t.Fatal(err)
	}
	gateway := chapa.New(chapa.Config{SecretKey: "sk", WebhookSecret: chapaWebhookSecret, BaseURL: fakeChapa.srv.URL})
	router, err := NewRouter(Options{HasuraWebhookSecret: hasuraHookSecret}, Deps{
		Auth:          authSvc,
		Payments:      payment.NewService(db, gateway, payment.Config{ReturnURL: "https://x.test/done"}),
		Recipes:       recipe.NewService(db, objects),
		Notifications: notification.NewService(mail, db),
		Ready:         db,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &harness{t: t, router: router, db: db, mail: mail, objects: objects, chapa: fakeChapa}
}

// client is one caller (own IP, so rate limits don't interfere) holding the refresh cookie
// like a browser would.
type client struct {
	h      *harness
	ip     string
	cookie string
}

func (h *harness) newClient() *client {
	h.nextIP++
	return &client{h: h, ip: fmt.Sprintf("192.0.2.%d", h.nextIP)}
}

func (c *client) do(method, path string, body interface{}, hdr map[string]string) *httptest.ResponseRecorder {
	c.h.t.Helper()
	var rdr io.Reader
	ct := ""
	switch b := body.(type) {
	case nil:
	case []byte:
		rdr = bytes.NewReader(b)
	default:
		raw, _ := json.Marshal(b)
		rdr, ct = bytes.NewReader(raw), "application/json"
	}
	req := httptest.NewRequest(method, path, rdr)
	req.RemoteAddr = c.ip + ":4000"
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	if c.cookie != "" {
		req.AddCookie(&http.Cookie{Name: "refresh_token", Value: c.cookie})
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	c.h.router.ServeHTTP(rec, req)
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == "refresh_token" {
			c.cookie = ck.Value // "" when the server clears it
		}
	}
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("not JSON (%d): %q", rec.Code, rec.Body.String())
	}
	return m
}

// errorOf returns "code: message" of a standard error response, failing the test if the
// body doesn't follow the standard format.
func errorOf(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code      string `json:"code"`
			Message   string `json:"message"`
			RequestID string `json:"request_id"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Error.Code == "" || body.Error.Message == "" {
		t.Fatalf("not a standard error body (%d): %s", rec.Code, rec.Body.String())
	}
	if want := rec.Header().Get("X-Request-ID"); body.Error.RequestID == "" || body.Error.RequestID != want {
		t.Fatalf("request_id %q does not match X-Request-ID %q", body.Error.RequestID, want)
	}
	return body.Error.Code + ": " + body.Error.Message
}

func expect(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status %d, want %d: %s", rec.Code, want, rec.Body.String())
	}
}

// signup registers and logs in a fresh user.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// ---- journeys ----

func signed(secret string, body []byte) map[string]string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	return map[string]string{"X-Chapa-Signature": hex.EncodeToString(m.Sum(nil)), "Content-Type": "application/json"}
}

// The payment provider's webhook: authenticated by signature, and never trusted for the outcome.
func TestChapaWebhook(t *testing.T) {
	h := newHarness(t)
	buyer := h.db.AddUser("Buyer", "buyer@x.co")
	h.db.AddRecipe(1, "chef-id", "Doro Wat", "150")
	hook := h.newClient()

	// A purchase started the normal way (through the initiate_payment action).
	rec := hook.act("initiate_payment", map[string]int{"recipe_id": 1}, asUser(buyer.ID))
	expect(t, rec, 200)
	txRef := decode(t, rec)["tx_ref"].(string)

	webhook := func(body string, hdr map[string]string) *httptest.ResponseRecorder {
		return hook.do("POST", v1+"/webhooks/chapa", []byte(body), hdr)
	}
	payload := fmt.Sprintf(`{"tx_ref":%q,"status":"success"}`, txRef)

	// Forged webhooks never mark anything paid.
	expect(t, webhook(payload, nil), 401)
	expect(t, webhook(payload, signed("wrong-secret", []byte(payload))), 401)
	expect(t, webhook(`not json`, signed(chapaWebhookSecret, []byte(`not json`))), 400)
	if h.db.Purchases[txRef].Status != "pending" || h.chapa.verifyHits != 0 {
		t.Fatal("unauthenticated webhooks must have no effect and must not reach Chapa")
	}

	// Authentic webhook, but Chapa says it isn't paid: the payload's own "status" is ignored.
	h.chapa.status = "pending"
	expect(t, webhook(payload, signed(chapaWebhookSecret, []byte(payload))), 200)
	if h.db.Purchases[txRef].Status != "pending" {
		t.Fatal("must follow Chapa's verify result, not the webhook body")
	}

	// Chapa says paid, but the wrong amount: refuse (5xx, so Chapa retries).
	h.chapa.status, h.chapa.amount = "success", "1.00"
	expect(t, webhook(payload, signed(chapaWebhookSecret, []byte(payload))), 500)
	if h.db.Purchases[txRef].Status != "pending" {
		t.Fatal("underpayment must not complete the purchase")
	}

	// Correct payment.
	h.chapa.amount = "150.00"
	expect(t, webhook(payload, signed(chapaWebhookSecret, []byte(payload))), 200)
	if h.db.Purchases[txRef].Status != "success" {
		t.Fatalf("purchase status %q", h.db.Purchases[txRef].Status)
	}

	// Retried webhooks are harmless and don't hit Chapa again.
	hits := h.chapa.verifyHits
	expect(t, webhook(payload, signed(chapaWebhookSecret, []byte(payload))), 200)
	if h.chapa.verifyHits != hits {
		t.Fatal("completed purchase was re-verified")
	}
	unknown := `{"tx_ref":"bp-does-not-exist"}`
	expect(t, webhook(unknown, signed(chapaWebhookSecret, []byte(unknown))), 200)
}

func TestHasuraWebhooks(t *testing.T) {
	h := newHarness(t)
	c := h.newClient()
	hdr := map[string]string{"X-Webhook-Secret": hasuraHookSecret}

	registered := map[string]interface{}{"event": map[string]interface{}{"data": map[string]interface{}{"new": map[string]string{"email": "new@x.co", "name": "Newbie"}}}}
	expect(t, c.do("POST", v1+"/webhooks/hasura/user-registered", registered, nil), 401)
	expect(t, c.do("POST", v1+"/webhooks/hasura/user-registered", registered, map[string]string{"X-Webhook-Secret": "wrong"}), 401)
	if len(h.mail.Messages()) != 0 {
		t.Fatal("unauthenticated webhook sent mail")
	}
	expect(t, c.do("POST", v1+"/webhooks/hasura/user-registered", registered, hdr), 200)
	if m := h.mail.Messages(); len(m) != 1 || m[0].To != "new@x.co" || !strings.Contains(m[0].Body, "Newbie") {
		t.Fatalf("welcome mail: %+v", m)
	}

	// A purchase event carries ids; the handler looks up who and what.
	buyer := h.db.AddUser("Buyer", "buyer@x.co")
	h.db.AddRecipe(5, "chef-id", "Doro Wat", "150")
	purchase := func(oldStatus, newStatus string, recipeID int) map[string]interface{} {
		row := func(status string) map[string]interface{} {
			return map[string]interface{}{"user_id": buyer.ID, "recipe_id": recipeID, "status": status, "created_at": "2026-01-02T10:00:00+00:00"}
		}
		return map[string]interface{}{"event": map[string]interface{}{"data": map[string]interface{}{"old": row(oldStatus), "new": row(newStatus)}}}
	}
	expect(t, c.do("POST", v1+"/webhooks/hasura/purchase-confirmed", purchase("pending", "failed", 5), hdr), 200)
	expect(t, c.do("POST", v1+"/webhooks/hasura/purchase-confirmed", purchase("success", "success", 5), hdr), 200)
	if len(h.mail.Messages()) != 1 {
		t.Fatal("only the change into success may email the buyer")
	}
	expect(t, c.do("POST", v1+"/webhooks/hasura/purchase-confirmed", purchase("pending", "success", 5), hdr), 200)
	msgs := h.mail.Messages()
	if len(msgs) != 2 || msgs[1].To != "buyer@x.co" || !strings.Contains(msgs[1].Body, "Doro Wat") || !strings.Contains(msgs[1].Body, "2 January 2026") {
		t.Fatalf("confirmation mail: %+v", msgs)
	}

	// Lookup failures and mail failures are 5xx, so Hasura retries the event.
	expect(t, c.do("POST", v1+"/webhooks/hasura/purchase-confirmed", purchase("pending", "success", 999), hdr), 404)
	h.mail.SendErr = errors.New("smtp down")
	expect(t, c.do("POST", v1+"/webhooks/hasura/purchase-confirmed", purchase("pending", "success", 5), hdr), 500)
}

func TestScheduledCleanupOfExpiredTokens(t *testing.T) {
	h := newHarness(t)
	c := h.newClient()
	hdr := map[string]string{"X-Webhook-Secret": hasuraHookSecret}
	u := h.db.AddUser("Someone", "s@x.co")
	h.db.Refresh["live"], h.db.RefreshExpiry["live"] = u.ID, time.Now().Add(time.Hour)
	h.db.Refresh["dead"], h.db.RefreshExpiry["dead"] = u.ID, time.Now().Add(-time.Hour)
	h.db.Resets["old"] = testutil.ResetRow{UserID: u.ID, Expires: time.Now().Add(-time.Minute)}

	expect(t, c.do("POST", v1+"/webhooks/hasura/cleanup-expired-tokens", map[string]string{}, nil), 401)
	rec := c.do("POST", v1+"/webhooks/hasura/cleanup-expired-tokens", map[string]string{}, hdr)
	expect(t, rec, 200)
	if decode(t, rec)["deleted"] != 2.0 {
		t.Fatalf("%s", rec.Body)
	}
	if _, stillThere := h.db.Refresh["live"]; !stillThere || len(h.db.Resets) != 0 {
		t.Fatal("only expired tokens may be removed")
	}
}

func TestOperationalEndpoints(t *testing.T) {
	h := newHarness(t)
	c := h.newClient()

	expect(t, c.do("GET", "/healthz", nil, nil), 200)
	expect(t, c.do("GET", "/readyz", nil, nil), 200)
	h.db.PingErr = errors.New("hasura down") // liveness stays green, readiness goes red
	expect(t, c.do("GET", "/healthz", nil, nil), 200)
	expect(t, c.do("GET", "/readyz", nil, nil), 503)

	if id := c.do("GET", "/healthz", nil, nil).Header().Get("X-Request-ID"); len(id) < 8 {
		t.Fatalf("no generated request id: %q", id)
	}
	if id := c.do("GET", "/healthz", nil, map[string]string{"X-Request-ID": "abc-123"}).Header().Get("X-Request-ID"); id != "abc-123" {
		t.Fatalf("safe inbound id not propagated: %q", id)
	}
	if id := c.do("GET", "/healthz", nil, map[string]string{"X-Request-ID": "bad id\nfake log line"}).Header().Get("X-Request-ID"); id == "" || strings.ContainsAny(id, " \n") {
		t.Fatalf("unsafe inbound id must be replaced: %q", id)
	}
}

func TestLoginIsRateLimitedPerClient(t *testing.T) {
	h := newHarness(t)
	c := h.newClient()
	var last *httptest.ResponseRecorder
	for i := 0; i < 7; i++ {
		last = c.act("login", map[string]string{"email": "nobody@x.co", "password": "wrong-password"}, anonymous)
	}
	// Hasura can only parse an action's error as {message, code}; anything else shows users "parse-failed".
	if code, msg := actionFailure(t, last, 429); code != "too_many_requests" || msg == "" {
		t.Fatalf("7th rapid login attempt: code=%q message=%q", code, msg)
	}
	// Another client is unaffected.
	actionFailure(t, h.newClient().act("login", map[string]string{"email": "nobody@x.co", "password": "wrong-password"}, anonymous), 401)
}

// Every failure, whichever layer produces it, uses the same body and stable codes.
func TestWebhookAndProbeErrorsAreStandardised(t *testing.T) {
	h := newHarness(t)
	anon := h.newClient()

	cases := []struct {
		name   string
		rec    *httptest.ResponseRecorder
		status int
		code   string
	}{
		{"bad webhook secret", anon.do("POST", v1+"/webhooks/hasura/user-registered", map[string]string{}, nil), 401, "unauthorized"},
		{"bad chapa signature", anon.do("POST", v1+"/webhooks/chapa", []byte("{}"), nil), 401, "invalid_signature"},
		{"unknown route", anon.do("GET", "/nope", nil, nil), 404, "not_found"},
		{"removed REST route", anon.do("POST", v1+"/auth/login", map[string]string{}, nil), 404, "not_found"},
		{"wrong method", anon.do("GET", v1+"/webhooks/chapa", nil, nil), 405, "method_not_allowed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expect(t, tc.rec, tc.status)
			if got := errorOf(t, tc.rec); !strings.HasPrefix(got, tc.code+": ") {
				t.Fatalf("code: got %q, want %s", got, tc.code)
			}
		})
	}

	h.db.PingErr = errors.New("down")
	notReady := anon.do("GET", "/readyz", nil, nil)
	expect(t, notReady, 503)
	if got := errorOf(t, notReady); !strings.HasPrefix(got, "service_unavailable: ") {
		t.Fatal(got)
	}
}

// Internal failures never leak their cause to the client.
func TestInternalErrorsAreOpaque(t *testing.T) {
	h := newHarness(t)
	h.db.Failures["GetUserByEmail"] = errors.New("pq: password authentication failed for user hasura_admin")

	rec := h.newClient().act("login", map[string]string{"email": "buyer@x.co", "password": "correct-horse"}, anonymous)
	expect(t, rec, 500)
	body := decode(t, rec)
	if body["code"] != "internal_error" || body["message"] != "Internal server error" {
		t.Fatalf("%s", rec.Body)
	}
	if strings.Contains(rec.Body.String(), "hasura_admin") {
		t.Fatalf("internal detail leaked: %s", rec.Body)
	}
}

func TestOversizedWebhookBodiesAreRejected(t *testing.T) {
	h := newHarness(t)
	huge := []byte(`{"event":{"data":{"new":{"email":"a@b.co","name":"` + strings.Repeat("x", 2<<20) + `"}}}}`)
	rec := h.newClient().do("POST", v1+"/webhooks/hasura/user-registered", huge, map[string]string{"X-Webhook-Secret": hasuraHookSecret, "Content-Type": "application/json"})
	expect(t, rec, 413)
}

var (
	jpegBytes = append([]byte("\xff\xd8\xff\xe0"), bytes.Repeat([]byte{0}, 64)...)
	htmlBytes = []byte("<html><script>alert(document.cookie)</script></html>")
)
