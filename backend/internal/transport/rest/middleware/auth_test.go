package middleware

import (
	"net/http/httptest"
	"strings"
	"testing"

	"food-recipe/internal/domain"
	"food-recipe/internal/infrastructure/jwt"

	"github.com/gin-gonic/gin"
)

func setup(t *testing.T) (*gin.Engine, *jwt.Manager) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tm, err := jwt.NewManager(strings.Repeat("a", 32), strings.Repeat("b", 32))
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.GET("/me", RequireAuth(tm), func(c *gin.Context) { c.String(200, c.GetString(CtxUserID)+"|"+c.GetString(CtxRole)) })
	r.POST("/hook", RequireWebhookSecret("s3cret"), func(c *gin.Context) { c.Status(200) })
	return r, tm
}

func do(r *gin.Engine, method, path string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// Token validation itself (algorithm, expiry, issuer...) is tested in package jwt;
// here we test how the middleware applies it.
func TestRequireAuth(t *testing.T) {
	r, tm := setup(t)
	sub := domain.User{ID: "user-1", Role: "user"}
	access, _ := tm.NewAccess(sub)
	refresh, _ := tm.NewRefresh(sub)

	cases := []struct {
		name   string
		header string
		want   int
	}{
		{"valid", "Bearer " + access, 200},
		{"scheme is case-insensitive", "bearer " + access, 200},
		{"missing", "", 401},
		{"wrong scheme", "Basic " + access, 401},
		{"no token after scheme", "Bearer ", 401},
		{"garbage", "Bearer nope", 401},
		{"refresh token must not work as access token", "Bearer " + refresh, 401},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hdr := map[string]string{}
			if tc.header != "" {
				hdr["Authorization"] = tc.header
			}
			if got := do(r, "GET", "/me", hdr).Code; got != tc.want {
				t.Fatalf("got %d want %d", got, tc.want)
			}
		})
	}

	if body := do(r, "GET", "/me", map[string]string{"Authorization": "Bearer " + access}).Body.String(); body != "user-1|user" {
		t.Fatalf("identity not placed in context: %q", body)
	}
}

func TestRequireWebhookSecret(t *testing.T) {
	r, _ := setup(t)
	if got := do(r, "POST", "/hook", nil).Code; got != 401 {
		t.Fatalf("no header: %d", got)
	}
	if got := do(r, "POST", "/hook", map[string]string{"X-Webhook-Secret": "wrong"}).Code; got != 401 {
		t.Fatalf("wrong: %d", got)
	}
	if got := do(r, "POST", "/hook", map[string]string{"X-Webhook-Secret": "s3cret"}).Code; got != 200 {
		t.Fatalf("right: %d", got)
	}
	// An unset secret must never authorise an empty header.
	r2 := gin.New()
	r2.POST("/h", RequireWebhookSecret(""), func(c *gin.Context) { c.Status(200) })
	if got := do(r2, "POST", "/h", nil).Code; got != 401 {
		t.Fatalf("empty secret: %d", got)
	}
}
