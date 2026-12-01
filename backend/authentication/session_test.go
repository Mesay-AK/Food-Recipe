package authentication

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"food-recipe/config"
	"food-recipe/database"
	"food-recipe/handler"
)

// fakeHasura implements just enough of Hasura for the session flows: a user table
// with one user, and a refresh_tokens table keyed by token hash.
type fakeHasura struct {
	mu     sync.Mutex
	tokens map[string]string // hash -> user id
	user   map[string]interface{}
}

func (f *fakeHasura) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Query     string                 `json:"query"`
		Variables map[string]interface{} `json:"variables"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	f.mu.Lock()
	defer f.mu.Unlock()

	reply := func(v interface{}) { json.NewEncoder(w).Encode(map[string]interface{}{"data": v}) }
	switch {
	case strings.Contains(req.Query, "insert_refresh_tokens_one"):
		obj := req.Variables["object"].(map[string]interface{})
		f.tokens[obj["token"].(string)] = obj["user_id"].(string)
		reply(map[string]interface{}{"insert_refresh_tokens_one": map[string]string{"__typename": "x"}})
	case strings.Contains(req.Query, "delete_refresh_tokens"):
		where := req.Variables["where"].(map[string]interface{})
		var returned []interface{}
		if tok, ok := where["token"]; ok { // consume / logout
			hash := tok.(map[string]interface{})["_eq"].(string)
			if uid, found := f.tokens[hash]; found {
				delete(f.tokens, hash)
				returned = append(returned, map[string]interface{}{"user_id": uid, "expires_at": "2999-01-01T00:00:00+00:00"})
			}
		} else if u, ok := where["user_id"]; ok { // revoke all
			uid := u.(map[string]interface{})["_eq"].(string)
			for h, owner := range f.tokens {
				if owner == uid {
					delete(f.tokens, h)
				}
			}
		} // else: pruning expired tokens, nothing to do
		reply(map[string]interface{}{"delete_refresh_tokens": map[string]interface{}{"returning": returned, "affected_rows": len(returned)}})
	case strings.Contains(req.Query, "users("):
		reply(map[string]interface{}{"users": []interface{}{f.user}})
	default:
		http.Error(w, "unexpected query", 500)
	}
}

func setup(t *testing.T) *fakeHasura {
	f := &fakeHasura{tokens: map[string]string{}, user: map[string]interface{}{
		"id": "u1", "name": "Abebe", "email": "a@b.co", "role": "user",
		"password": mustHash(t, "correct-horse"),
	}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	c := &config.Config{
		HasuraEndpoint: srv.URL, HasuraAdminSecret: "x",
		JWTSecret: strings.Repeat("a", 32), JWTRefreshSecret: strings.Repeat("b", 32),
	}
	database.Configure(c)
	handler.Configure(c)
	return f
}

func mustHash(t *testing.T, p string) string {
	h, err := handler.HashPassword(p)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestLoginStoresOnlyHashedRefreshToken(t *testing.T) {
	f := setup(t)
	_, refresh, err := LoginUser("A@B.co", "correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	if _, plaintext := f.tokens[refresh]; plaintext || len(f.tokens) != 1 {
		t.Fatal("refresh token must be stored hashed")
	}
	if _, ok := f.tokens[handler.HashToken(refresh)]; !ok {
		t.Fatal("hash of token not stored")
	}
}

func TestLoginWrongPasswordIsInvalidCredentials(t *testing.T) {
	setup(t)
	_, _, err := LoginUser("a@b.co", "wrong-password")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password: %v", err)
	}
}

func TestRefreshRotatesAndDetectsReplay(t *testing.T) {
	f := setup(t)
	_, r1, err := LoginUser("a@b.co", "correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	// A second device is logged in too: multiple sessions must coexist.
	_, other, _ := LoginUser("a@b.co", "correct-horse")
	if len(f.tokens) != 2 {
		t.Fatalf("expected 2 sessions, have %d", len(f.tokens))
	}

	access, r2, err := RefreshSession(r1)
	if err != nil || access == "" || r2 == "" || r2 == r1 {
		t.Fatalf("rotation failed: %v", err)
	}
	if _, err := handler.ParseAccessToken(access); err != nil {
		t.Fatalf("new access token invalid: %v", err)
	}

	// Presenting the already-used token again is replay: rejected, and it revokes
	// every session, including the legitimately rotated one and the other device.
	if _, _, err := RefreshSession(r1); !errors.Is(err, database.ErrInvalidRefreshToken) {
		t.Fatalf("replay not rejected: %v", err)
	}
	if len(f.tokens) != 0 {
		t.Fatalf("sessions should be revoked after replay, have %d", len(f.tokens))
	}
	if _, _, err := RefreshSession(r2); !errors.Is(err, database.ErrInvalidRefreshToken) {
		t.Fatal("rotated token must be revoked after replay")
	}
	_ = other
}

func TestRefreshRejectsAccessTokenAndGarbage(t *testing.T) {
	setup(t)
	access, _, _ := LoginUser("a@b.co", "correct-horse")
	for _, tok := range []string{access, "garbage", ""} {
		if _, _, err := RefreshSession(tok); !errors.Is(err, database.ErrInvalidRefreshToken) {
			t.Errorf("%q accepted: %v", tok, err)
		}
	}
}
