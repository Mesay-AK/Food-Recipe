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
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strconv"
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

func newHarness(t *testing.T, origins ...string) *harness {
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
	router, err := NewRouter(Options{HasuraWebhookSecret: hasuraHookSecret, CORSAllowedOrigins: origins}, Deps{
		Auth:          authSvc,
		Payments:      payment.NewService(db, gateway, payment.Config{ReturnURL: "https://x.test/done"}),
		Recipes:       recipe.NewService(db, objects),
		Notifications: notification.NewService(mail, db),
		Tokens:        tokens,
		Ready:         db,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &harness{t: t, router: router, db: db, mail: mail, objects: objects, chapa: fakeChapa}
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
func (c *client) signup(name, email string) {
	t := c.h.t
	t.Helper()
	expect(t, c.do("POST", v1+"/auth/register", map[string]string{"name": name, "email": email, "password": "correct-horse"}, nil), 201)
	rec := c.do("POST", v1+"/auth/login", map[string]string{"email": email, "password": "correct-horse"}, nil)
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
	expect(t, c.do("POST", v1+"/auth/register", map[string]string{"name": "Abebe", "email": "abebe@x.co", "password": "correct-horse"}, nil), 201)
	expect(t, c.do("POST", v1+"/auth/register", map[string]string{"name": "Other", "email": "ABEBE@x.co", "password": "correct-horse"}, nil), 409)  // case-insensitive
	expect(t, c.do("POST", v1+"/auth/register", map[string]string{"name": "Other", "email": " abebe@x.co", "password": "correct-horse"}, nil), 409) // surrounding whitespace is trimmed, same account
	expect(t, c.do("POST", v1+"/auth/register", map[string]string{"name": "ab", "email": "bad", "password": "x"}, nil), 400)
	for _, u := range h.db.Users {
		if u.PasswordHash == "correct-horse" || u.Role != "user" {
			t.Fatalf("stored user must have hashed password and role=user: %+v", u)
		}
	}

	// Login: unknown user and wrong password are indistinguishable.
	wrong := c.do("POST", v1+"/auth/login", map[string]string{"email": "abebe@x.co", "password": "wrong-password"}, nil)
	unknown := c.do("POST", v1+"/auth/login", map[string]string{"email": "nobody@x.co", "password": "wrong-password"}, nil)
	expect(t, wrong, 401)
	expect(t, unknown, 401)
	// Same code and message (request ids legitimately differ).
	if errorOf(t, wrong) != errorOf(t, unknown) {
		t.Fatalf("login responses differ:\n%s\n%s", wrong.Body, unknown.Body)
	}

	ok := c.do("POST", v1+"/auth/login", map[string]string{"email": "Abebe@x.co", "password": "correct-horse"}, nil)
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
	expect(t, c.do("POST", v1+"/recipes", nil, nil), 400) // authenticated, but no form
	anon := h.newClient()
	expect(t, anon.do("POST", v1+"/recipes", nil, nil), 401)
	anon.access = "garbage"
	expect(t, anon.do("POST", v1+"/recipes", nil, nil), 401)

	// Refresh rotates the cookie; replaying the old one is theft and kills all sessions.
	old := c.cookie
	rec := c.do("POST", v1+"/auth/refresh", nil, nil)
	expect(t, rec, 200)
	if c.cookie == "" || c.cookie == old {
		t.Fatal("refresh cookie was not rotated")
	}
	rotated := c.cookie
	thief := h.newClient()
	thief.cookie = old
	expect(t, thief.do("POST", v1+"/auth/refresh", nil, nil), 401)
	if thief.cookie != "" {
		t.Fatal("rejected refresh must clear the cookie")
	}
	victim := h.newClient()
	victim.cookie = rotated
	expect(t, victim.do("POST", v1+"/auth/refresh", nil, nil), 401) // legit session revoked too

	// Password reset
	reset := h.newClient()
	known := reset.do("POST", v1+"/auth/forgot-password", map[string]string{"email": "abebe@x.co"}, nil)
	unknownEmail := reset.do("POST", v1+"/auth/forgot-password", map[string]string{"email": "nobody@x.co"}, nil)
	expect(t, known, 200)
	expect(t, unknownEmail, 200)
	if known.Body.String() != unknownEmail.Body.String() {
		t.Fatal("forgot-password must not reveal whether the email exists")
	}
	eventually(t, "reset email", func() bool { return len(h.mail.Resets()) == 1 })
	if h.mail.Resets()[0].To != "abebe@x.co" {
		t.Fatalf("reset sent to %q", h.mail.Resets()[0].To)
	}
	resetToken := h.mail.Resets()[0].Token

	expect(t, reset.do("POST", v1+"/auth/reset-password", map[string]string{"token": "bogus-token", "password": "brand-new-password"}, nil), 400)
	expect(t, reset.do("POST", v1+"/auth/reset-password", map[string]string{"token": resetToken, "password": "short"}, nil), 400)
	expect(t, reset.do("POST", v1+"/auth/reset-password", map[string]string{"token": resetToken, "password": "brand-new-password"}, nil), 200)
	expect(t, reset.do("POST", v1+"/auth/reset-password", map[string]string{"token": resetToken, "password": "another-password"}, nil), 400) // single use

	expect(t, c.do("POST", v1+"/auth/login", map[string]string{"email": "abebe@x.co", "password": "correct-horse"}, nil), 401)
	rec = c.do("POST", v1+"/auth/login", map[string]string{"email": "abebe@x.co", "password": "brand-new-password"}, nil)
	expect(t, rec, 200)

	// Logout ends the session.
	logoutCookie := c.cookie
	expect(t, c.do("POST", v1+"/auth/logout", nil, nil), 200)
	if c.cookie != "" {
		t.Fatal("logout must clear the cookie")
	}
	revived := h.newClient()
	revived.cookie = logoutCookie
	expect(t, revived.do("POST", v1+"/auth/refresh", nil, nil), 401)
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
		return c.do("POST", v1+"/recipes", body, map[string]string{"Content-Type": ct})
	}

	// Disguised HTML is rejected by content sniffing and leaves nothing behind.
	expect(t, upload(alice, map[string]string{"title": "Evil"}, jpegBytes, htmlBytes), 400)
	if h.objects.Count() != 0 || len(h.db.Recipes) != 0 {
		t.Fatalf("failed upload left data behind: objects=%d recipes=%d", h.objects.Count(), len(h.db.Recipes))
	}
	expect(t, upload(alice, map[string]string{"title": ""}, jpegBytes), 400)

	rec := upload(alice, map[string]string{"title": "Doro Wat", "description": "Spicy"}, jpegBytes, jpegBytes)
	expect(t, rec, 201)
	created := decode(t, rec)["recipe"].(map[string]interface{})
	recipeID := intFrom(created["id"])
	images := created["images"].([]interface{})
	img1, img2 := intFrom(images[0].(map[string]interface{})["id"]), intFrom(images[1].(map[string]interface{})["id"])
	if h.objects.Count() != 2 || h.db.FeaturedImage(recipeID) != img1 {
		t.Fatalf("objects=%d featured=%d want %d", h.objects.Count(), h.db.FeaturedImage(recipeID), img1)
	}

	// Bob can't touch Alice's images.
	expect(t, bob.do("DELETE", fmt.Sprintf(v1+"/recipes/%d/images/%d", recipeID, img1), nil, nil), 403)
	expect(t, bob.do("PUT", fmt.Sprintf(v1+"/recipes/%d/images/%d/featured", recipeID, img2), nil, nil), 403)
	if h.objects.Count() != 2 || h.db.FeaturedImage(recipeID) != img1 {
		t.Fatal("rejected requests must not change anything")
	}
	expect(t, alice.do("DELETE", fmt.Sprintf(v1+"/recipes/%d/images/99999", recipeID), nil, nil), 404)
	expect(t, alice.do("DELETE", fmt.Sprintf(v1+"/recipes/%d/images/abc", recipeID), nil, nil), 400)

	// Alice can.
	expect(t, alice.do("PUT", fmt.Sprintf(v1+"/recipes/%d/images/%d/featured", recipeID, img2), nil, nil), 200)
	if h.db.FeaturedImage(recipeID) != img2 {
		t.Fatal("featured image not updated")
	}
	expect(t, alice.do("DELETE", fmt.Sprintf(v1+"/recipes/%d/images/%d", recipeID, img1), nil, nil), 200)
	if h.objects.Count() != 1 || len(h.db.Images) != 1 {
		t.Fatalf("delete should remove the object and the row: objects=%d rows=%d", h.objects.Count(), len(h.db.Images))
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
	expect(t, anon.do("POST", v1+"/payments", map[string]int{"recipe_id": 1}, nil), 401)
	expect(t, buyer.do("POST", v1+"/payments", map[string]string{}, nil), 400)
	expect(t, buyer.do("POST", v1+"/payments", map[string]int{"recipe_id": 99}, nil), 404)
	expect(t, buyer.do("POST", v1+"/payments", map[string]int{"recipe_id": 2}, nil), 400) // not for sale
	rec := buyer.do("POST", v1+"/payments", map[string]int{"recipe_id": 1}, nil)
	expect(t, rec, 200)
	body := decode(t, rec)
	checkout, txRef := body["checkout_url"].(string), body["tx_ref"].(string)
	if checkout != "https://chapa.test/pay/"+txRef {
		t.Fatalf("checkout %q does not match tx_ref %q", checkout, txRef)
	}
	if p := h.db.Purchases[txRef]; p == nil || p.Status != "pending" || p.Amount != "150.00" {
		t.Fatalf("pending purchase: %+v", p)
	}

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
	expect(t, anon.do("POST", v1+"/payments/"+txRef+"/verify", nil, nil), 401)
	expect(t, other.do("POST", v1+"/payments/"+txRef+"/verify", nil, nil), 404)
	expect(t, buyer.do("POST", v1+"/payments/bp-nope/verify", nil, nil), 404)
	rec = buyer.do("POST", v1+"/payments/"+txRef+"/verify", nil, nil)
	expect(t, rec, 200)
	if decode(t, rec)["status"] != "success" {
		t.Fatalf("verify: %s", rec.Body)
	}

	// Can't buy twice.
	expect(t, buyer.do("POST", v1+"/payments", map[string]int{"recipe_id": 1}, nil), 409)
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
		req := httptest.NewRequest("OPTIONS", v1+"/auth/login", nil)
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
		last = c.do("POST", v1+"/auth/login", map[string]string{"email": "nobody@x.co", "password": "wrong-password"}, nil).Code
	}
	if last != 429 {
		t.Fatalf("7th rapid login attempt got %d, want 429", last)
	}
	// Another client is unaffected.
	expect(t, h.newClient().do("POST", v1+"/auth/login", map[string]string{"email": "nobody@x.co", "password": "wrong-password"}, nil), 401)
}

func TestRoutesAreVersionedAndBodiesAreBounded(t *testing.T) {
	h := newHarness(t)
	c := h.newClient()

	// Pre-v1 paths are gone, not silently aliased.
	for _, path := range []string{"/login", "/register", "/refresh-token", "/webhooks", "/payments/initiate"} {
		expect(t, c.do("POST", path, map[string]string{}, nil), 404)
	}

	// JSON bodies are capped, so a huge payload is rejected rather than buffered.
	huge := []byte(`{"email":"a@b.co","password":"` + strings.Repeat("x", 2<<20) + `"}`)
	expect(t, c.do("POST", v1+"/auth/login", huge, map[string]string{"Content-Type": "application/json"}), 413)
}

// Every failure, whichever layer produces it, uses the same body and stable codes.
func TestErrorResponsesAreStandardised(t *testing.T) {
	h := newHarness(t)
	h.db.AddRecipe(1, "chef-id", "Doro Wat", "150")
	h.db.AddRecipe(2, "chef-id", "Free salad", "0")
	c := h.newClient()
	c.signup("Buyer", "buyer@x.co")
	anon := h.newClient()

	cases := []struct {
		name   string
		rec    *httptest.ResponseRecorder
		status int
		code   string
	}{
		{"malformed body", c.do("POST", v1+"/auth/login", []byte("{"), map[string]string{"Content-Type": "application/json"}), 400, "invalid_request"},
		{"rule violation", c.do("POST", v1+"/auth/register", map[string]string{"name": "ab", "email": "x@y.co", "password": "correct-horse"}, nil), 400, "invalid_input"},
		{"duplicate", c.do("POST", v1+"/auth/register", map[string]string{"name": "Buyer", "email": "buyer@x.co", "password": "correct-horse"}, nil), 409, "email_taken"},
		{"bad credentials", anon.do("POST", v1+"/auth/login", map[string]string{"email": "no@x.co", "password": "wrong-password"}, nil), 401, "invalid_credentials"},
		{"missing token", anon.do("POST", v1+"/recipes", nil, nil), 401, "unauthorized"},
		{"no refresh cookie", anon.do("POST", v1+"/auth/refresh", nil, nil), 401, "invalid_refresh_token"},
		{"bad reset token", anon.do("POST", v1+"/auth/reset-password", map[string]string{"token": "nope-nope", "password": "brand-new-password"}, nil), 400, "invalid_reset_token"},
		{"unknown recipe", c.do("POST", v1+"/payments", map[string]int{"recipe_id": 99}, nil), 404, "not_found"},
		{"not for sale", c.do("POST", v1+"/payments", map[string]int{"recipe_id": 2}, nil), 400, "not_for_sale"},
		{"bad id param", c.do("DELETE", v1+"/recipes/abc/images/1", nil, nil), 400, "invalid_request"},
		{"missing image", c.do("DELETE", v1+"/recipes/1/images/99999", nil, nil), 404, "not_found"},
		{"bad webhook secret", anon.do("POST", v1+"/webhooks/hasura/user-registered", map[string]string{}, nil), 401, "unauthorized"},
		{"bad chapa signature", anon.do("POST", v1+"/webhooks/chapa", []byte("{}"), nil), 401, "invalid_signature"},
		{"unknown route", anon.do("GET", "/nope", nil, nil), 404, "not_found"},
		{"wrong method", anon.do("GET", v1+"/auth/login", nil, nil), 405, "method_not_allowed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expect(t, tc.rec, tc.status)
			if got := errorOf(t, tc.rec); !strings.HasPrefix(got, tc.code+": ") {
				t.Fatalf("code: got %q, want %s", got, tc.code)
			}
		})
	}

	// Rate limiting and readiness use the same format.
	for i := 0; i < 6; i++ {
		anon.do("POST", v1+"/auth/login", map[string]string{"email": "no@x.co", "password": "wrong-password"}, nil)
	}
	limited := anon.do("POST", v1+"/auth/login", map[string]string{"email": "no@x.co", "password": "wrong-password"}, nil)
	expect(t, limited, 429)
	if got := errorOf(t, limited); !strings.HasPrefix(got, "too_many_requests: ") {
		t.Fatal(got)
	}
	h.db.PingErr = errors.New("down")
	notReady := c.do("GET", "/readyz", nil, nil)
	expect(t, notReady, 503)
	if got := errorOf(t, notReady); !strings.HasPrefix(got, "service_unavailable: ") {
		t.Fatal(got)
	}
}

// Internal failures never leak their cause to the client.
func TestInternalErrorsAreOpaque(t *testing.T) {
	h := newHarness(t)
	c := h.newClient()
	c.signup("Buyer", "buyer@x.co")
	h.db.Failures["GetUserByEmail"] = errors.New("pq: password authentication failed for user hasura_admin")

	rec := h.newClient().do("POST", v1+"/auth/login", map[string]string{"email": "buyer@x.co", "password": "correct-horse"}, nil)
	expect(t, rec, 500)
	if got := errorOf(t, rec); got != "internal_error: Internal server error" {
		t.Fatal(got)
	}
	if strings.Contains(rec.Body.String(), "hasura_admin") {
		t.Fatalf("internal detail leaked: %s", rec.Body)
	}
}
