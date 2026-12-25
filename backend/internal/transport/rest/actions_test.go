package rest

import (
	"encoding/base64"
	"net/http/httptest"
	"strings"
	"testing"
)

// These tests speak Hasura's action protocol directly: the envelope Hasura sends, the shared
// secret header, session variables identifying the caller, and the {"message","code"} error
// format Hasura turns into GraphQL errors. (The integration suite checks the same actions
// through a real Hasura.)

func (c *client) act(name string, input any, session map[string]string) *httptest.ResponseRecorder {
	c.h.t.Helper()
	body := map[string]any{"action": map[string]string{"name": name}, "input": input, "session_variables": session}
	return c.do("POST", "/actions/"+name, body, map[string]string{"X-Webhook-Secret": hasuraHookSecret})
}

func asUser(id string) map[string]string {
	return map[string]string{"x-hasura-role": "user", "x-hasura-user-id": id}
}

var anonymous = map[string]string{"x-hasura-role": "anonymous"}

// actionFailure checks Hasura's error format and returns the code.
func actionFailure(t *testing.T, rec *httptest.ResponseRecorder, status int) (code, message string) {
	t.Helper()
	expect(t, rec, status)
	body := decode(t, rec)
	code, _ = body["code"].(string)
	message, _ = body["message"].(string)
	if code == "" || message == "" {
		t.Fatalf("an action error needs both message and code: %s", rec.Body)
	}
	if _, wrapped := body["error"]; wrapped {
		t.Fatalf("action errors are flat, not the REST envelope: %s", rec.Body)
	}
	return code, message
}

func TestActionsRequireTheSharedSecret(t *testing.T) {
	h := newHarness(t)
	c := h.newClient()
	body := map[string]any{"input": map[string]string{"email": "a@b.co", "password": "x"}, "session_variables": anonymous}
	expect(t, c.do("POST", "/actions/login", body, nil), 401)
	expect(t, c.do("POST", "/actions/login", body, map[string]string{"X-Webhook-Secret": "wrong"}), 401)
	// Without the secret anybody could claim any identity in the session variables.
	upload := map[string]any{"input": map[string]any{"recipe_id": 1, "filename": "a.jpg", "content_base64": "AAAA"}, "session_variables": asUser("someone")}
	expect(t, c.do("POST", "/actions/upload_recipe_image", upload, nil), 401)
}

func TestActionsAccountJourney(t *testing.T) {
	h := newHarness(t)
	c := h.newClient()

	expect(t, c.act("register", map[string]string{"name": "Abebe", "email": "abebe@x.co", "password": "correct-horse"}, anonymous), 200)
	if code, _ := actionFailure(t, c.act("register", map[string]string{"name": "Other", "email": "ABEBE@x.co", "password": "correct-horse"}, anonymous), 409); code != "email_taken" {
		t.Fatal(code)
	}
	if code, msg := actionFailure(t, c.act("register", map[string]string{"name": "Abe", "email": "x@y.co", "password": "short"}, anonymous), 400); code != "invalid_input" || !strings.Contains(msg, "password") {
		t.Fatalf("%s %s", code, msg)
	}

	if code, _ := actionFailure(t, c.act("login", map[string]string{"email": "abebe@x.co", "password": "wrong-password"}, anonymous), 401); code != "invalid_credentials" {
		t.Fatal(code)
	}
	if code, _ := actionFailure(t, c.act("login", map[string]string{"email": "", "password": ""}, anonymous), 400); code != "invalid_input" {
		t.Fatal(code)
	}

	rec := c.act("login", map[string]string{"email": "abebe@x.co", "password": "correct-horse"}, anonymous)
	expect(t, rec, 200)
	token, _ := decode(t, rec)["access_token"].(string)
	if token == "" {
		t.Fatalf("%s", rec.Body)
	}
	// The refresh token travels only in the cookie Hasura forwards, never in the body.
	cookie := rec.Header().Get("Set-Cookie")
	for _, attr := range []string{"refresh_token=", "HttpOnly", "Secure", "SameSite=Lax"} {
		if !strings.Contains(cookie, attr) {
			t.Fatalf("cookie missing %q: %s", attr, cookie)
		}
	}
	if strings.Contains(rec.Body.String(), "refresh") {
		t.Fatalf("refresh token leaked into the body: %s", rec.Body)
	}

	// Refresh rotates the cookie; replaying the old one is theft and ends every session.
	old := c.cookie
	expect(t, c.act("refresh_token", map[string]any{}, anonymous), 200)
	if c.cookie == "" || c.cookie == old {
		t.Fatal("refresh cookie was not rotated")
	}
	thief := h.newClient()
	thief.cookie = old
	if code, _ := actionFailure(t, thief.act("refresh_token", map[string]any{}, anonymous), 401); code != "invalid_refresh_token" {
		t.Fatal(code)
	}
	if thief.cookie != "" {
		t.Fatal("a rejected refresh must clear the cookie")
	}
	victim := h.newClient()
	victim.cookie = c.cookie
	actionFailure(t, victim.act("refresh_token", map[string]any{}, anonymous), 401) // the real session is revoked too
	if code, _ := actionFailure(t, h.newClient().act("refresh_token", map[string]any{}, anonymous), 401); code != "invalid_refresh_token" {
		t.Fatal("no cookie, no session")
	}

	// Logout.
	expect(t, c.act("login", map[string]string{"email": "abebe@x.co", "password": "correct-horse"}, anonymous), 200)
	kept := c.cookie
	expect(t, c.act("logout", map[string]any{}, anonymous), 200)
	if c.cookie != "" {
		t.Fatal("logout must clear the cookie")
	}
	revived := h.newClient()
	revived.cookie = kept
	actionFailure(t, revived.act("refresh_token", map[string]any{}, anonymous), 401)

	// Password reset: the same answer for known and unknown addresses.
	known := c.act("forgot_password", map[string]string{"email": "abebe@x.co"}, anonymous)
	unknown := c.act("forgot_password", map[string]string{"email": "nobody@x.co"}, anonymous)
	expect(t, known, 200)
	expect(t, unknown, 200)
	if known.Body.String() != unknown.Body.String() {
		t.Fatal("forgot_password must not reveal whether the email exists")
	}
	eventually(t, "reset email", func() bool { return len(h.mail.Resets()) == 1 })
	resetToken := h.mail.Resets()[0].Token
	if code, _ := actionFailure(t, c.act("reset_password", map[string]string{"token": resetToken, "password": "short"}, anonymous), 400); code != "invalid_input" {
		t.Fatal(code)
	}
	expect(t, c.act("reset_password", map[string]string{"token": resetToken, "password": "brand-new-password"}, anonymous), 200)
	if code, _ := actionFailure(t, c.act("reset_password", map[string]string{"token": resetToken, "password": "another-password"}, anonymous), 400); code != "invalid_reset_token" {
		t.Fatal(code)
	}
	expect(t, c.act("login", map[string]string{"email": "abebe@x.co", "password": "brand-new-password"}, anonymous), 200)
}

func TestActionsRecipeImages(t *testing.T) {
	h := newHarness(t)
	owner := h.db.AddUser("Owner", "owner@x.co")
	other := h.db.AddUser("Other", "other@x.co")
	h.db.AddRecipe(1, owner.ID, "Doro Wat", "")
	c := h.newClient()
	jpeg64 := base64.StdEncoding.EncodeToString(jpegBytes)
	upload := func(who map[string]string, recipe int, b64 string) *httptest.ResponseRecorder {
		return c.act("upload_recipe_image", map[string]any{"recipe_id": recipe, "filename": "photo.jpg", "content_base64": b64}, who)
	}

	first := upload(asUser(owner.ID), 1, jpeg64)
	expect(t, first, 200)
	out := decode(t, first)
	if out["is_featured"] != true || out["recipe_id"] != 1.0 || !strings.HasPrefix(out["image_url"].(string), "https://") || out["id"] == nil {
		t.Fatalf("first photo should be the cover: %v", out)
	}
	second := decode(t, upload(asUser(owner.ID), 1, jpeg64))
	if second["is_featured"] != false {
		t.Fatalf("only the first photo is the cover: %v", second)
	}
	if h.objects.Count() != 2 || len(h.db.Images) != 2 {
		t.Fatalf("objects=%d rows=%d", h.objects.Count(), len(h.db.Images))
	}

	// Who may upload.
	if code, _ := actionFailure(t, upload(anonymous, 1, jpeg64), 401); code != "unauthorized" {
		t.Fatal(code)
	}
	if code, _ := actionFailure(t, upload(asUser(other.ID), 1, jpeg64), 403); code != "forbidden" {
		t.Fatal(code)
	}
	if code, msg := actionFailure(t, upload(asUser(owner.ID), 99, jpeg64), 404); code != "not_found" || msg != "Recipe not found" {
		t.Fatalf("%s %s", code, msg)
	}

	// What may be uploaded: real images only, whatever the name or type claims.
	html := base64.StdEncoding.EncodeToString(htmlBytes)
	for name, payload := range map[string]string{"disguised html": html, "not base64": "%%%not-base64%%%", "empty": ""} {
		if code, _ := actionFailure(t, upload(asUser(owner.ID), 1, payload), 400); code != "invalid_image" {
			t.Fatalf("%s: %s", name, code)
		}
	}
	if h.objects.Count() != 2 || len(h.db.Images) != 2 {
		t.Fatalf("rejected uploads left data behind: objects=%d rows=%d", h.objects.Count(), len(h.db.Images))
	}

	// A recipe holds at most 10 photos.
	for i := 2; i < 10; i++ {
		expect(t, upload(asUser(owner.ID), 1, jpeg64), 200)
	}
	if code, msg := actionFailure(t, upload(asUser(owner.ID), 1, jpeg64), 400); code != "invalid_input" || !strings.Contains(msg, "10") {
		t.Fatalf("%s %s", code, msg)
	}

	// Deleting removes both the file and the row, for the owner only.
	imgID := int(out["id"].(float64))
	del := func(who map[string]string, recipe, image int) *httptest.ResponseRecorder {
		return c.act("delete_recipe_image", map[string]any{"recipe_id": recipe, "image_id": image}, who)
	}
	if code, _ := actionFailure(t, del(asUser(other.ID), 1, imgID), 403); code != "forbidden" {
		t.Fatal(code)
	}
	actionFailure(t, del(asUser(owner.ID), 2, imgID), 404) // wrong recipe
	expect(t, del(asUser(owner.ID), 1, imgID), 200)
	if h.objects.Count() != 9 || len(h.db.Images) != 9 {
		t.Fatalf("objects=%d rows=%d", h.objects.Count(), len(h.db.Images))
	}
}

func TestActionsPayments(t *testing.T) {
	h := newHarness(t)
	chef := h.db.AddUser("Chef", "chef@x.co")
	buyer := h.db.AddUser("Buyer", "buyer@x.co")
	other := h.db.AddUser("Other", "other@x.co")
	h.db.AddRecipe(1, chef.ID, "Doro Wat", "150")
	h.db.AddRecipe(2, chef.ID, "Free salad", "0")
	c := h.newClient()
	initiate := func(who map[string]string, recipe int) *httptest.ResponseRecorder {
		return c.act("initiate_payment", map[string]any{"recipe_id": recipe}, who)
	}

	actionFailure(t, initiate(anonymous, 1), 401)
	if code, msg := actionFailure(t, initiate(asUser(buyer.ID), 99), 404); code != "not_found" || msg != "Recipe not found" {
		t.Fatalf("%s %s", code, msg)
	}
	if code, _ := actionFailure(t, initiate(asUser(buyer.ID), 2), 400); code != "not_for_sale" {
		t.Fatal(code)
	}
	if code, _ := actionFailure(t, initiate(asUser(chef.ID), 1), 400); code != "own_recipe" {
		t.Fatal(code)
	}

	rec := initiate(asUser(buyer.ID), 1)
	expect(t, rec, 200)
	out := decode(t, rec)
	txRef, _ := out["tx_ref"].(string)
	if !strings.HasPrefix(txRef, "bp-") || out["checkout_url"] != "https://chapa.test/pay/"+txRef {
		t.Fatalf("%v", out)
	}
	if p := h.db.Purchases[txRef]; p == nil || p.Status != "pending" || p.Amount != "150.00" || p.UserID != buyer.ID {
		t.Fatalf("pending purchase: %+v", p)
	}

	verify := func(who map[string]string) *httptest.ResponseRecorder {
		return c.act("verify_payment", map[string]string{"tx_ref": txRef}, who)
	}
	// Only the buyer can ask; everyone else is told it does not exist.
	if code, msg := actionFailure(t, verify(asUser(other.ID)), 404); code != "not_found" || msg != "Purchase not found" {
		t.Fatalf("%s %s", code, msg)
	}
	h.chapa.status, h.chapa.amount = "success", "150.00"
	verified := verify(asUser(buyer.ID))
	expect(t, verified, 200)
	if decode(t, verified)["status"] != "success" {
		t.Fatalf("%s", verified.Body)
	}
	if code, _ := actionFailure(t, initiate(asUser(buyer.ID), 1), 409); code != "already_purchased" {
		t.Fatal(code)
	}
}

func TestActionsRejectMalformedAndOversizedRequests(t *testing.T) {
	h := newHarness(t)
	c := h.newClient()
	hdr := map[string]string{"X-Webhook-Secret": hasuraHookSecret, "Content-Type": "application/json"}

	if code, _ := actionFailure(t, c.do("POST", "/actions/login", []byte("{"), hdr), 400); code != "invalid_request" {
		t.Fatal(code)
	}
	huge := []byte(`{"input":{"email":"a@b.co","password":"` + strings.Repeat("x", 2<<20) + `"},"session_variables":{}}`)
	if code, _ := actionFailure(t, c.do("POST", "/actions/login", huge, hdr), 413); code != "payload_too_large" {
		t.Fatal(code)
	}
}
