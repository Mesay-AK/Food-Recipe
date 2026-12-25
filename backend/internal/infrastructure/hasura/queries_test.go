package hasura

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"food-recipe/internal/domain"
)

// These tests pin down what each operation sends to Hasura (filters, inputs) and how it
// reads the reply. They can't prove the queries match your real schema, but they catch
// regressions in the parts that carry security meaning: single-use tokens, idempotent
// purchase transitions and ownership filters.

type capture struct {
	query string
	vars  map[string]interface{}
}

func fakeHasura(t *testing.T, reply string) (*Client, *capture) {
	t.Helper()
	got := &capture{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Query     string                 `json:"query"`
			Variables map[string]interface{} `json:"variables"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		got.query, got.vars = req.Query, req.Variables
		w.Write([]byte(reply))
	}))
	t.Cleanup(srv.Close)
	return New(srv.URL, "admin"), got
}

// jsonEq compares a captured variable to the expected JSON-shaped value.
func jsonEq(t *testing.T, name string, got, want interface{}) {
	t.Helper()
	raw, _ := json.Marshal(want)
	var normalized interface{}
	json.Unmarshal(raw, &normalized)
	if !reflect.DeepEqual(got, normalized) {
		g, _ := json.Marshal(got)
		t.Errorf("%s:\n got  %s\n want %s", name, g, raw)
	}
}

var bg = context.Background()

func TestConsumeRefreshToken(t *testing.T) {
	future := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	c, got := fakeHasura(t, `{"data":{"delete_refresh_tokens":{"returning":[{"user_id":"u1","expires_at":"`+future+`"}]}}}`)

	uid, err := c.ConsumeRefreshToken(bg, "hash1")
	if err != nil || uid != "u1" {
		t.Fatalf("%q %v", uid, err)
	}
	jsonEq(t, "where", got.vars["where"], map[string]interface{}{"token": map[string]interface{}{"_eq": "hash1"}})
	if !strings.Contains(got.query, "delete_refresh_tokens") {
		t.Fatal("must be a delete so the token is single-use")
	}

	for name, reply := range map[string]string{
		"unknown": `{"data":{"delete_refresh_tokens":{"returning":[]}}}`,
		"expired": `{"data":{"delete_refresh_tokens":{"returning":[{"user_id":"u1","expires_at":"2000-01-01T00:00:00+00:00"}]}}}`,
	} {
		c, _ := fakeHasura(t, reply)
		if _, err := c.ConsumeRefreshToken(bg, "h"); !errors.Is(err, domain.ErrInvalidRefreshToken) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestStoreRefreshTokenPrunesOnlyExpiredAndStoresHash(t *testing.T) {
	var calls []capture
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req capture
		var body struct {
			Query     string                 `json:"query"`
			Variables map[string]interface{} `json:"variables"`
		}
		json.NewDecoder(r.Body).Decode(&body)
		req.query, req.vars = body.Query, body.Variables
		calls = append(calls, req)
		w.Write([]byte(`{"data":{}}`))
	}))
	defer srv.Close()

	exp := time.Now().Add(time.Hour)
	if err := New(srv.URL, "x").StoreRefreshToken(bg, "u1", "hash", exp); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 {
		t.Fatalf("expected prune + insert, got %d calls", len(calls))
	}
	where, _ := json.Marshal(calls[0].vars["where"])
	if !strings.Contains(string(where), "_lt") || !strings.Contains(string(where), "u1") {
		t.Fatalf("prune must only target this user's EXPIRED tokens (other sessions stay): %s", where)
	}
	obj := calls[1].vars["object"].(map[string]interface{})
	if obj["token"] != "hash" || obj["user_id"] != "u1" {
		t.Fatalf("insert: %v", obj)
	}
}

func TestConsumePasswordResetToken(t *testing.T) {
	future := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	c, got := fakeHasura(t, `{"data":{"delete_reset_requests":{"returning":[{"user_id":"u1","expiration_time":"`+future+`"}]}}}`)
	if uid, err := c.ConsumePasswordResetToken(bg, "h"); err != nil || uid != "u1" {
		t.Fatalf("%q %v", uid, err)
	}
	if !strings.Contains(got.query, "delete_reset_requests") {
		t.Fatal("reset tokens must be consumed by deletion")
	}

	for name, reply := range map[string]string{
		"unknown": `{"data":{"delete_reset_requests":{"returning":[]}}}`,
		"expired": `{"data":{"delete_reset_requests":{"returning":[{"user_id":"u1","expiration_time":"2000-01-01T00:00:00+00:00"}]}}}`,
	} {
		c, _ := fakeHasura(t, reply)
		if _, err := c.ConsumePasswordResetToken(bg, "h"); !errors.Is(err, domain.ErrInvalidResetToken) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestUpdateUserPassword(t *testing.T) {
	c, got := fakeHasura(t, `{"data":{"update_users":{"affected_rows":1}}}`)
	if err := c.UpdateUserPassword(bg, "u1", "newhash"); err != nil {
		t.Fatal(err)
	}
	jsonEq(t, "where", got.vars["where"], map[string]interface{}{"id": map[string]interface{}{"_eq": "u1"}})
	jsonEq(t, "set", got.vars["set"], map[string]interface{}{"password": "newhash"})

	c, _ = fakeHasura(t, `{"data":{"update_users":{"affected_rows":0}}}`)
	if err := c.UpdateUserPassword(bg, "ghost", "x"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("updating a missing user must not look like success: %v", err)
	}
}

func TestInsertUserSendsRoleAndHash(t *testing.T) {
	c, got := fakeHasura(t, `{"data":{"insert_users_one":{"id":"u1","name":"A","email":"a@b.co","role":"user"}}}`)
	u, err := c.InsertUser(bg, domain.User{Name: "A", Email: "a@b.co", PasswordHash: "hash", Role: "user"})
	if err != nil || u.ID != "u1" {
		t.Fatalf("%+v %v", u, err)
	}
	jsonEq(t, "object", got.vars["object"], map[string]interface{}{"name": "A", "email": "a@b.co", "password": "hash", "role": "user"})
}

func TestPurchaseQueries(t *testing.T) {
	// Numeric columns may arrive as numbers or strings.
	c, got := fakeHasura(t, `{"data":{"purchases":[{"id":7,"user_id":"u1","recipe_id":42,"amount":"150.00","status":"pending","tx_ref":"bp-1"}]}}`)
	p, err := c.GetPurchaseByTxRef(bg, "bp-1")
	if err != nil || p.ID != "7" || p.RecipeID != 42 || p.Amount != "150.00" || p.Status != domain.PurchasePending {
		t.Fatalf("%+v %v", p, err)
	}
	jsonEq(t, "where", got.vars["where"], map[string]interface{}{"tx_ref": map[string]interface{}{"_eq": "bp-1"}})

	c, _ = fakeHasura(t, `{"data":{"purchases":[]}}`)
	if _, err := c.GetPurchaseByTxRef(bg, "x"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("%v", err)
	}

	c, got = fakeHasura(t, `{"data":{"purchases":[{"tx_ref":"bp-1"}]}}`)
	if ok, err := c.HasSuccessfulPurchase(bg, "u1", 42); err != nil || !ok {
		t.Fatalf("%v %v", ok, err)
	}
	where, _ := json.Marshal(got.vars["where"])
	for _, want := range []string{`"u1"`, `42`, `"success"`} {
		if !strings.Contains(string(where), want) {
			t.Errorf("ownership filter missing %s: %s", want, where)
		}
	}
}

func TestSetPendingPurchaseStatusIsGuardedAndIdempotent(t *testing.T) {
	c, got := fakeHasura(t, `{"data":{"update_purchases":{"affected_rows":1}}}`)
	if changed, err := c.SetPendingPurchaseStatus(bg, "bp-1", domain.PurchaseSuccess); err != nil || !changed {
		t.Fatalf("%v %v", changed, err)
	}
	// The update must be conditional on status=pending, otherwise concurrent webhooks
	// could both "win" and finished purchases could be rewritten.
	where, _ := json.Marshal(got.vars["where"])
	if !strings.Contains(string(where), `"bp-1"`) || !strings.Contains(string(where), `"pending"`) {
		t.Fatalf("transition must be guarded by status=pending: %s", where)
	}
	jsonEq(t, "set", got.vars["set"], map[string]interface{}{"status": "success"})

	c, _ = fakeHasura(t, `{"data":{"update_purchases":{"affected_rows":0}}}`)
	if changed, err := c.SetPendingPurchaseStatus(bg, "bp-1", domain.PurchaseSuccess); err != nil || changed {
		t.Fatalf("second caller must see changed=false: %v %v", changed, err)
	}
}

func TestInsertPendingPurchase(t *testing.T) {
	c, got := fakeHasura(t, `{"data":{"insert_purchases_one":{"__typename":"purchases"}}}`)
	err := c.InsertPendingPurchase(bg, domain.Purchase{UserID: "u1", RecipeID: 5, Amount: "10.00", TxRef: "bp-9", Status: domain.PurchaseSuccess})
	if err != nil {
		t.Fatal(err)
	}
	obj := got.vars["object"].(map[string]interface{})
	if obj["status"] != "pending" { // callers can't smuggle in a paid status
		t.Fatalf("status must always start as pending: %v", obj["status"])
	}
	if obj["user_id"] != "u1" || obj["tx_ref"] != "bp-9" || obj["amount"] != "10.00" || obj["recipe_id"] != float64(5) {
		t.Fatalf("%v", obj)
	}
}

func TestRecipeQueries(t *testing.T) {
	c, _ := fakeHasura(t, `{"data":{"recipes":[{"id":3,"title":"Doro","user_id":"chef","price":150.5}]}}`)
	r, err := c.GetRecipe(bg, 3)
	if err != nil || r.Price != "150.5" || r.OwnerID != "chef" {
		t.Fatalf("%+v %v", r, err)
	}
	c, _ = fakeHasura(t, `{"data":{"recipes":[{"id":3,"title":"Doro","user_id":"chef","price":null}]}}`)
	if r, _ := c.GetRecipe(bg, 3); r.Price != "" {
		t.Fatalf("null price must read as empty (not for sale): %q", r.Price)
	}
	c, _ = fakeHasura(t, `{"data":{"recipes":[]}}`)
	if _, err := c.GetRecipe(bg, 3); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}

	c, _ = fakeHasura(t, `{"data":{"recipe_images":[{"id":9,"recipe_id":3,"image_url":"https://x/y.jpg","recipe":{"user_id":"chef"}}]}}`)
	img, owner, err := c.GetRecipeImageWithOwner(bg, 9)
	if err != nil || owner != "chef" || img.RecipeID != 3 || img.URL != "https://x/y.jpg" {
		t.Fatalf("%+v %q %v", img, owner, err)
	}
}

func TestUpdateFeaturedImageFilters(t *testing.T) {
	c, got := fakeHasura(t, `{"data":{"set":{"affected_rows":1},"unset":{"affected_rows":2}}}`)
	if err := c.UpdateFeaturedImage(bg, 3, 9); err != nil {
		t.Fatal(err)
	}
	target, _ := json.Marshal(got.vars["target"])
	others, _ := json.Marshal(got.vars["others"])
	// The new featured image must belong to the recipe, and "others" must exclude it.
	if !strings.Contains(string(target), `"recipe_id"`) || !strings.Contains(string(target), `9`) || !strings.Contains(string(target), `3`) {
		t.Errorf("target filter: %s", target)
	}
	if !strings.Contains(string(others), `"_neq":9`) || !strings.Contains(string(others), `"recipe_id"`) {
		t.Errorf("others filter: %s", others)
	}

	c, _ = fakeHasura(t, `{"data":{"set":{"affected_rows":0},"unset":{"affected_rows":2}}}`)
	if err := c.UpdateFeaturedImage(bg, 3, 999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("image from another recipe must be rejected: %v", err)
	}
}

func TestDeleteRecipeImage(t *testing.T) {
	c, _ := fakeHasura(t, `{"data":{"delete_recipe_images":{"affected_rows":1}}}`)
	if err := c.DeleteRecipeImage(bg, 9); err != nil {
		t.Fatal(err)
	}
	c, _ = fakeHasura(t, `{"data":{"delete_recipe_images":{"affected_rows":0}}}`)
	if err := c.DeleteRecipeImage(bg, 9); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("%v", err)
	}
}

func TestInsertRecipeWithImages(t *testing.T) {
	c, got := fakeHasura(t, `{"data":{"insert_recipes_one":{"id":1,"recipe_images":[{"id":10,"image_url":"https://x/a.jpg","is_featured":true}]}}}`)
	out, err := c.InsertRecipeWithImages(bg, domain.Recipe{
		OwnerID: "u1", Title: "T", Description: "D",
		Images: []domain.RecipeImage{{URL: "https://x/a.jpg", IsFeatured: true}},
	})
	if err != nil || out.ID != 1 || out.Title != "T" || len(out.Images) != 1 || out.Images[0].ID != 10 || out.Images[0].RecipeID != 1 {
		t.Fatalf("%+v %v", out, err)
	}
	obj := got.vars["object"].(map[string]interface{})
	imgs := obj["recipe_images"].(map[string]interface{})["data"].([]interface{})
	if obj["user_id"] != "u1" || len(imgs) != 1 || imgs[0].(map[string]interface{})["is_featured"] != true {
		t.Fatalf("%v", obj)
	}
}

func TestInsertRecipeImageAndCount(t *testing.T) {
	c, got := fakeHasura(t, `{"data":{"insert_recipe_images_one":{"id":7,"recipe_id":3,"image_url":"https://res.cloudinary.com/d/image/upload/v1/a.jpg","is_featured":true}}}`)
	img, err := c.InsertRecipeImage(bg, 3, "https://res.cloudinary.com/d/image/upload/v1/a.jpg", true)
	if err != nil || img.ID != 7 || img.RecipeID != 3 || !img.IsFeatured {
		t.Fatalf("%+v %v", img, err)
	}
	obj := got.vars["object"].(map[string]interface{})
	if obj["recipe_id"] != float64(3) || obj["is_featured"] != true {
		t.Fatalf("%v", obj)
	}

	c, got = fakeHasura(t, `{"data":{"recipe_images_aggregate":{"aggregate":{"count":4}}}}`)
	if n, err := c.CountRecipeImages(bg, 3); err != nil || n != 4 {
		t.Fatalf("%d %v", n, err)
	}
	jsonEq(t, "where", got.vars["where"], map[string]interface{}{"recipe_id": map[string]interface{}{"_eq": 3}})
}

func TestDeleteExpiredTokens(t *testing.T) {
	c, got := fakeHasura(t, `{"data":{"sessions":{"affected_rows":2},"resets":{"affected_rows":1}}}`)
	n, err := c.DeleteExpiredTokens(bg)
	if err != nil || n != 3 {
		t.Fatalf("%d %v", n, err)
	}
	// Both tables, and only rows already past their expiry.
	if !strings.Contains(got.query, "delete_refresh_tokens") || !strings.Contains(got.query, "delete_reset_requests") || !strings.Contains(got.query, "_lt") {
		t.Fatalf("%s", got.query)
	}
	if _, ok := got.vars["now"]; !ok {
		t.Fatal("the cut-off time must be a variable")
	}
}
