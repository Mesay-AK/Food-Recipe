package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"food-recipe/config"
	"food-recipe/handler"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func setup(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	handler.Configure(&config.Config{JWTSecret: strings.Repeat("a", 32), JWTRefreshSecret: strings.Repeat("b", 32)})
	r := gin.New()
	r.GET("/me", RequireAuth(), func(c *gin.Context) { c.String(200, c.GetString(CtxUserID)) })
	r.POST("/hook", RequireWebhookSecret("s3cret"), func(c *gin.Context) { c.Status(200) })
	return r
}

func do(r *gin.Engine, method, path string, hdr map[string]string) int {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func TestRequireAuth(t *testing.T) {
	r := setup(t)

	good, err := handler.GenerateJWT(time.Minute, false, "n", "user-1", "e@x.co", "user", []string{"user"})
	if err != nil {
		t.Fatal(err)
	}
	refresh, _ := handler.GenerateJWT(time.Minute, true, "n", "user-1", "e@x.co", "user", []string{"user"})
	expired, _ := handler.GenerateJWT(-time.Minute, false, "n", "user-1", "e@x.co", "user", []string{"user"})
	none := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{"exp": time.Now().Add(time.Hour).Unix(), "iss": "hasura-auth"})
	noneTok, _ := none.SignedString(jwt.UnsafeAllowNoneSignatureType)

	cases := []struct {
		name   string
		header string
		want   int
	}{
		{"valid", "Bearer " + good, 200},
		{"missing", "", 401},
		{"wrong scheme", "Basic " + good, 401},
		{"garbage", "Bearer nope", 401},
		{"expired", "Bearer " + expired, 401},
		{"refresh token must not work as access token", "Bearer " + refresh, 401},
		{"alg none", "Bearer " + noneTok, 401},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hdr := map[string]string{}
			if tc.header != "" {
				hdr["Authorization"] = tc.header
			}
			if got := do(r, "GET", "/me", hdr); got != tc.want {
				t.Fatalf("got %d want %d", got, tc.want)
			}
		})
	}
}

func TestRequireWebhookSecret(t *testing.T) {
	r := setup(t)
	if got := do(r, "POST", "/hook", nil); got != 401 {
		t.Fatalf("no header: %d", got)
	}
	if got := do(r, "POST", "/hook", map[string]string{"X-Webhook-Secret": "wrong"}); got != 401 {
		t.Fatalf("wrong: %d", got)
	}
	if got := do(r, "POST", "/hook", map[string]string{"X-Webhook-Secret": "s3cret"}); got != 200 {
		t.Fatalf("right: %d", got)
	}
	// An unset secret must never authorise an empty header.
	r2 := gin.New()
	r2.POST("/h", RequireWebhookSecret(""), func(c *gin.Context) { c.Status(200) })
	if got := do(r2, "POST", "/h", nil); got != 401 {
		t.Fatalf("empty secret: %d", got)
	}
}

var _ = http.StatusOK
