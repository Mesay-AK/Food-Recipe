package api

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"food-recipe/internal/auth"
	"food-recipe/internal/config"
	"food-recipe/internal/payments"
	"food-recipe/internal/recipes"
	"food-recipe/internal/storage"
	"food-recipe/internal/testutil"
	"food-recipe/internal/token"

	"github.com/gin-gonic/gin"
)

// These tests drive the real router, real services, real JWTs, bcrypt and HMAC
// signatures. Only the outermost edges are fake: the database (in memory), Chapa, the
// mail server and the object store.

const (
	chapaWebhookSecret = "chapa-webhook-secret"
	hasuraHookSecret   = "0123456789-hasura-hook-secret-0123456789"
)

// ---- fakes ----

type fakeMailer struct {
	mu       sync.Mutex
	resets   []sentReset
	messages []sentMessage
	sendErr  error
}
type sentReset struct{ to, token string }
type sentMessage struct{ to, subject, body string }

func (f *fakeMailer) SendPasswordReset(_ context.Context, to, tok string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.resets = append(f.resets, sentReset{to, tok})
	return nil
}
func (f *fakeMailer) Send(_ context.Context, to, subject, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.sendErr != nil {
		return f.sendErr
	}
	f.messages = append(f.messages, sentMessage{to, subject, body})
	return nil
}
func (f *fakeMailer) resetCount() int   { f.mu.Lock(); defer f.mu.Unlock(); return len(f.resets) }
func (f *fakeMailer) messageCount() int { f.mu.Lock(); defer f.mu.Unlock(); return len(f.messages) }

type fakeObjects struct {
	mu      sync.Mutex
	live    map[string]bool
	counter int
}

func (o *fakeObjects) Upload(_ context.Context, f io.Reader, size int64, userID string) (string, error) {
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	if _, _, err := storage.DetectImageType(head[:n]); err != nil { // same sniffing as production
		return "", err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.counter++
	path := fmt.Sprintf("recipes/%s/%d.jpg", userID, o.counter)
	o.live[path] = true
	return "https://storage.googleapis.com/bkt/" + path, nil
}
func (o *fakeObjects) Delete(_ context.Context, p string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.live, p)
	return nil
}
func (o *fakeObjects) ObjectPath(u string) (string, error) {
	p, ok := strings.CutPrefix(u, "https://storage.googleapis.com/bkt/")
	if !ok {
		return "", errors.New("foreign url")
	}
	return p, nil
}
func (o *fakeObjects) count() int { o.mu.Lock(); defer o.mu.Unlock(); return len(o.live) }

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
	mail    *fakeMailer
	objects *fakeObjects
	chapa   *fakeChapa
	nextIP  int
}

func newHarness(t *testing.T, origins ...string) *harness {
	t.Helper()
	gin.SetMode(gin.TestMode)
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	db, mail := testutil.NewMemDB(), &fakeMailer{}
	objects := &fakeObjects{live: map[string]bool{}}
	chapa := newFakeChapa(t)

	tokens, err := token.NewManager(strings.Repeat("a", 32), strings.Repeat("b", 32))
	if err != nil {
		t.Fatal(err)
	}
	authSvc, err := auth.NewService(db, tokens, mail, auth.WithBcryptCost(bcrypt.MinCost))
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{HasuraWebhookSecret: hasuraHookSecret, CORSAllowedOrigins: origins}
	router := NewRouter(cfg, Deps{
		Auth: authSvc,
		Payments: payments.NewService(db, payments.Config{
			SecretKey: "sk", WebhookSecret: chapaWebhookSecret, ReturnURL: "https://x.test/done", BaseURL: chapa.srv.URL,
		}),
		Recipes: recipes.NewService(db, objects),
		Tokens:  tokens, Mailer: mail, DB: db,
	})
	return &harness{t: t, router: router, db: db, mail: mail, objects: objects, chapa: chapa}
}

// client is one API consumer (own IP, so rate limits don't interfere) holding its
// access token and refresh cookie like a browser would.
type client struct {
	h      *harness
	ip     string
	access string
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
	if c.access != "" {
		req.Header.Set("Authorization", "Bearer "+c.access)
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

func expect(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status %d, want %d: %s", rec.Code, want, rec.Body.String())
	}
}

// signup registers and logs in a fresh user.
func (c *client) signup(name, email string) {
	t := c.h.t
	t.Helper()
	expect(t, c.do("POST", "/register", map[string]string{"name": name, "email": email, "password": "correct-horse"}, nil), 201)
	rec := c.do("POST", "/login", map[string]string{"email": email, "password": "correct-horse"}, nil)
	expect(t, rec, 200)
	c.access = decode(t, rec)["access_token"].(string)
}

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

func TestAuthJourney(t *testing.T) {
	h := newHarness(t)
	c := h.newClient()

	// Registration
	expect(t, c.do("POST", "/register", map[string]string{"name": "Abebe", "email": "abebe@x.co", "password": "correct-horse"}, nil), 201)
	expect(t, c.do("POST", "/register", map[string]string{"name": "Other", "email": "ABEBE@x.co", "password": "correct-horse"}, nil), 409)  // case-insensitive
	expect(t, c.do("POST", "/register", map[string]string{"name": "Other", "email": " abebe@x.co", "password": "correct-horse"}, nil), 400) // padded input is invalid, not a new account
	expect(t, c.do("POST", "/register", map[string]string{"name": "ab", "email": "bad", "password": "x"}, nil), 400)
	for _, u := range h.db.Users {
		if u.Password == "correct-horse" || u.Role != "user" {
			t.Fatalf("stored user must have hashed password and role=user: %+v", u)
		}
	}

	// Login: unknown user and wrong password are indistinguishable.
	wrong := c.do("POST", "/login", map[string]string{"email": "abebe@x.co", "password": "wrong-password"}, nil)
	unknown := c.do("POST", "/login", map[string]string{"email": "nobody@x.co", "password": "wrong-password"}, nil)
	expect(t, wrong, 401)
	expect(t, unknown, 401)
	if wrong.Body.String() != unknown.Body.String() {
		t.Fatalf("login responses differ:\n%s\n%s", wrong.Body, unknown.Body)
	}

	ok := c.do("POST", "/login", map[string]string{"email": "Abebe@x.co", "password": "correct-horse"}, nil)
	expect(t, ok, 200)
	c.access = decode(t, ok)["access_token"].(string)
	cookie := ok.Header().Get("Set-Cookie")
	for _, attr := range []string{"refresh_token=", "HttpOnly", "Secure", "SameSite=Lax"} {
		if !strings.Contains(cookie, attr) {
			t.Fatalf("refresh cookie missing %q: %s", attr, cookie)
		}
	}
	if strings.Contains(ok.Body.String(), "refresh") {
		t.Fatal("refresh token must only travel in the cookie, never the body")
	}

	// The access token opens protected routes; absence/garbage does not.
	expect(t, c.do("POST", "/recipes", nil, nil), 400) // authenticated, but no form
	anon := h.newClient()
	expect(t, anon.do("POST", "/recipes", nil, nil), 401)
	anon.access = "garbage"
	expect(t, anon.do("POST", "/recipes", nil, nil), 401)

	// Refresh rotates the cookie; replaying the old one is theft and kills all sessions.
	old := c.cookie
	rec := c.do("POST", "/refresh-token", nil, nil)
	expect(t, rec, 200)
	if c.cookie == "" || c.cookie == old {
		t.Fatal("refresh cookie was not rotated")
	}
	rotated := c.cookie
	thief := h.newClient()
	thief.cookie = old
	expect(t, thief.do("POST", "/refresh-token", nil, nil), 401)
	if thief.cookie != "" {
		t.Fatal("rejected refresh must clear the cookie")
	}
	victim := h.newClient()
	victim.cookie = rotated
	expect(t, victim.do("POST", "/refresh-token", nil, nil), 401) // legit session revoked too

	// Password reset
	reset := h.newClient()
	known := reset.do("POST", "/auth/forgot-password", map[string]string{"email": "abebe@x.co"}, nil)
	unknownEmail := reset.do("POST", "/auth/forgot-password", map[string]string{"email": "nobody@x.co"}, nil)
	expect(t, known, 200)
	expect(t, unknownEmail, 200)
	if known.Body.String() != unknownEmail.Body.String() {
		t.Fatal("forgot-password must not reveal whether the email exists")
	}
	eventually(t, "reset email", func() bool { return h.mail.resetCount() == 1 })
	if h.mail.resets[0].to != "abebe@x.co" {
		t.Fatalf("reset sent to %q", h.mail.resets[0].to)
	}
	resetToken := h.mail.resets[0].token

	expect(t, reset.do("POST", "/auth/reset-password", map[string]string{"token": "bogus-token", "password": "brand-new-password"}, nil), 400)
	expect(t, reset.do("POST", "/auth/reset-password", map[string]string{"token": resetToken, "password": "short"}, nil), 400)
	expect(t, reset.do("POST", "/auth/reset-password", map[string]string{"token": resetToken, "password": "brand-new-password"}, nil), 200)
	expect(t, reset.do("POST", "/auth/reset-password", map[string]string{"token": resetToken, "password": "another-password"}, nil), 400) // single use

	expect(t, c.do("POST", "/login", map[string]string{"email": "abebe@x.co", "password": "correct-horse"}, nil), 401)
	rec = c.do("POST", "/login", map[string]string{"email": "abebe@x.co", "password": "brand-new-password"}, nil)
	expect(t, rec, 200)

	// Logout ends the session.
	logoutCookie := c.cookie
	expect(t, c.do("POST", "/auth/logout", nil, nil), 200)
	if c.cookie != "" {
		t.Fatal("logout must clear the cookie")
	}
	revived := h.newClient()
	revived.cookie = logoutCookie
	expect(t, revived.do("POST", "/refresh-token", nil, nil), 401)
}

func multipartBody(t *testing.T, fields map[string]string, files ...[]byte) (body []byte, contentType string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		w.WriteField(k, v)
	}
	for i, content := range files {
		h := textproto.MIMEHeader{}
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="images"; filename="photo%d.jpg"`, i))
		h.Set("Content-Type", "image/jpeg") // what a malicious client claims
		fw, _ := w.CreatePart(h)
		fw.Write(content)
	}
	w.Close()
	return buf.Bytes(), w.FormDataContentType()
}

var (
	jpegBytes = append([]byte("\xff\xd8\xff\xe0"), bytes.Repeat([]byte{0}, 64)...)
	htmlBytes = []byte("<html><script>alert(document.cookie)</script></html>")
)

func intFrom(v interface{}) int { n, _ := strconv.Atoi(fmt.Sprint(v)); return n }

func TestRecipeJourney(t *testing.T) {
	h := newHarness(t)
	alice, bob := h.newClient(), h.newClient()
	alice.signup("Alice", "alice@x.co")
	bob.signup("Bobby", "bob@x.co")

	upload := func(c *client, fields map[string]string, files ...[]byte) *httptest.ResponseRecorder {
		body, ct := multipartBody(t, fields, files...)
		return c.do("POST", "/recipes", body, map[string]string{"Content-Type": ct})
	}

	// Disguised HTML is rejected by content sniffing and leaves nothing behind.
	expect(t, upload(alice, map[string]string{"title": "Evil"}, jpegBytes, htmlBytes), 400)
	if h.objects.count() != 0 || len(h.db.Recipes) != 0 {
		t.Fatalf("failed upload left data behind: objects=%d recipes=%d", h.objects.count(), len(h.db.Recipes))
	}
	expect(t, upload(alice, map[string]string{"title": ""}, jpegBytes), 400)

	rec := upload(alice, map[string]string{"title": "Doro Wat", "description": "Spicy"}, jpegBytes, jpegBytes)
	expect(t, rec, 200)
	inserted := decode(t, rec)["recipe"].(map[string]interface{})["insert_recipes_one"].(map[string]interface{})
	recipeID := intFrom(inserted["id"])
	images := inserted["recipe_images"].([]interface{})
	img1, img2 := intFrom(images[0].(map[string]interface{})["id"]), intFrom(images[1].(map[string]interface{})["id"])
	if h.objects.count() != 2 || h.db.Featured[recipeID] != img1 {
		t.Fatalf("objects=%d featured=%d want %d", h.objects.count(), h.db.Featured[recipeID], img1)
	}

	// Bob can't touch Alice's images.
	expect(t, bob.do("DELETE", fmt.Sprintf("/recipe-images/%d", img1), nil, nil), 403)
	expect(t, bob.do("PUT", fmt.Sprintf("/recipe-images/%d/featured/%d", recipeID, img2), nil, nil), 403)
	if h.objects.count() != 2 || h.db.Featured[recipeID] != img1 {
		t.Fatal("rejected requests must not change anything")
	}
	expect(t, alice.do("DELETE", "/recipe-images/99999", nil, nil), 404)
	expect(t, alice.do("DELETE", "/recipe-images/abc", nil, nil), 400)

	// Alice can.
	expect(t, alice.do("PUT", fmt.Sprintf("/recipe-images/%d/featured/%d", recipeID, img2), nil, nil), 200)
	if h.db.Featured[recipeID] != img2 {
		t.Fatal("featured image not updated")
	}
	expect(t, alice.do("DELETE", fmt.Sprintf("/recipe-images/%d", img1), nil, nil), 200)
	if h.objects.count() != 1 || len(h.db.Images) != 1 {
		t.Fatalf("delete should remove the object and the row: objects=%d rows=%d", h.objects.count(), len(h.db.Images))
	}
}

func signed(secret string, body []byte) map[string]string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	return map[string]string{"X-Chapa-Signature": hex.EncodeToString(m.Sum(nil)), "Content-Type": "application/json"}
}

func TestPurchaseJourney(t *testing.T) {
	h := newHarness(t)
	h.db.AddRecipe(1, "chef-id", "Doro Wat", "150")
	h.db.AddRecipe(2, "chef-id", "Free salad", "0")
	buyer, other, anon := h.newClient(), h.newClient(), h.newClient()
	buyer.signup("Buyer", "buyer@x.co")
	other.signup("Other", "other@x.co")
	hook := h.newClient()

	// Starting a purchase
	expect(t, anon.do("POST", "/payments/initiate", map[string]int{"recipe_id": 1}, nil), 401)
	expect(t, buyer.do("POST", "/payments/initiate", map[string]string{}, nil), 400)
	expect(t, buyer.do("POST", "/payments/initiate", map[string]int{"recipe_id": 99}, nil), 404)
	expect(t, buyer.do("POST", "/payments/initiate", map[string]int{"recipe_id": 2}, nil), 400) // not for sale
	rec := buyer.do("POST", "/payments/initiate", map[string]int{"recipe_id": 1}, nil)
	expect(t, rec, 200)
	checkout := decode(t, rec)["checkout_url"].(string)
	txRef := strings.TrimPrefix(checkout, "https://chapa.test/pay/")
	if p := h.db.Purchases[txRef]; p == nil || p.Status != "pending" || p.Amount != "150.00" {
		t.Fatalf("pending purchase: %+v", p)
	}

	webhook := func(body string, hdr map[string]string) *httptest.ResponseRecorder {
		return hook.do("POST", "/webhooks", []byte(body), hdr)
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

	// Chapa says paid, but the wrong amount: refuse.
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

	// Verify endpoint: owner only.
	expect(t, anon.do("POST", "/payments/verify/"+txRef, nil, nil), 401)
	expect(t, other.do("POST", "/payments/verify/"+txRef, nil, nil), 404)
	expect(t, buyer.do("POST", "/payments/verify/bp-nope", nil, nil), 404)
	rec = buyer.do("POST", "/payments/verify/"+txRef, nil, nil)
	expect(t, rec, 200)
	if decode(t, rec)["status"] != "success" {
		t.Fatalf("verify: %s", rec.Body)
	}

	// Can't buy twice.
	expect(t, buyer.do("POST", "/payments/initiate", map[string]int{"recipe_id": 1}, nil), 409)
}

func TestHasuraWebhooks(t *testing.T) {
	h := newHarness(t)
	c := h.newClient()
	auth := map[string]string{"X-Webhook-Secret": hasuraHookSecret}

	registered := map[string]interface{}{"event": map[string]interface{}{"data": map[string]interface{}{"new": map[string]string{"email": "new@x.co", "name": "Newbie"}}}}
	expect(t, c.do("POST", "/webhook/user-registered", registered, nil), 401)
	expect(t, c.do("POST", "/webhook/user-registered", registered, map[string]string{"X-Webhook-Secret": "wrong"}), 401)
	if h.mail.messageCount() != 0 {
		t.Fatal("unauthenticated webhook sent mail")
	}
	expect(t, c.do("POST", "/webhook/user-registered", registered, auth), 200)
	if h.mail.messageCount() != 1 || h.mail.messages[0].to != "new@x.co" || !strings.Contains(h.mail.messages[0].body, "Newbie") {
		t.Fatalf("welcome mail: %+v", h.mail.messages)
	}

	purchase := func(status string) map[string]interface{} {
		return map[string]interface{}{"event": map[string]interface{}{"data": map[string]interface{}{"new": map[string]string{
			"email": "buyer@x.co", "status": status, "recipe_name": "Doro Wat", "purchase_date": "2026-01-01"}}}}
	}
	expect(t, c.do("POST", "/webhook/purchase-confirmed", purchase("pending"), auth), 200)
	if h.mail.messageCount() != 1 {
		t.Fatal("a pending purchase must not trigger a confirmation email")
	}
	expect(t, c.do("POST", "/webhook/purchase-confirmed", purchase("success"), auth), 200)
	if h.mail.messageCount() != 2 {
		t.Fatal("confirmation email not sent")
	}

	h.mail.sendErr = errors.New("smtp down")
	expect(t, c.do("POST", "/webhook/purchase-confirmed", purchase("success"), auth), 500) // lets Hasura retry
}

func TestOperationalEndpoints(t *testing.T) {
	h := newHarness(t, "https://app.example.com")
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

	preflight := func(r http.Handler, origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("OPTIONS", "/login", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", "POST")
		req.Header.Set("Access-Control-Request-Headers", "content-type")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}
	allowed := preflight(h.router, "https://app.example.com")
	if allowed.Header().Get("Access-Control-Allow-Origin") != "https://app.example.com" || allowed.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("allowed origin not granted: %v", allowed.Header())
	}
	if preflight(h.router, "https://evil.example").Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("disallowed origin granted")
	}
	if preflight(newHarness(t).router, "https://app.example.com").Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("CORS must be off unless configured")
	}
}

func TestRateLimitingOnLogin(t *testing.T) {
	h := newHarness(t)
	c := h.newClient()
	var last int
	for i := 0; i < 7; i++ {
		last = c.do("POST", "/login", map[string]string{"email": "nobody@x.co", "password": "wrong-password"}, nil).Code
	}
	if last != 429 {
		t.Fatalf("7th rapid login attempt got %d, want 429", last)
	}
	// Another client is unaffected.
	expect(t, h.newClient().do("POST", "/login", map[string]string{"email": "nobody@x.co", "password": "wrong-password"}, nil), 401)
}
