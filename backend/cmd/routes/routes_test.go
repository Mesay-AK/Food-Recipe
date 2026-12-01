package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"food-recipe/config"
	"food-recipe/database"
)

func newRouter(t *testing.T, hasuraStatus *int, origins ...string) http.Handler {
	t.Helper()
	hasura := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(*hasuraStatus)
		w.Write([]byte(`{"data":{"__typename":"query_root"}}`))
	}))
	t.Cleanup(hasura.Close)

	cfg := &config.Config{
		HasuraEndpoint: hasura.URL, HasuraAdminSecret: "x",
		HasuraWebhookSecret: strings.Repeat("w", 32),
		CORSAllowedOrigins:  origins,
	}
	database.Configure(cfg)
	return SetupRoutes(cfg)
}

func serve(h http.Handler, method, path string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestHealthAndReadiness(t *testing.T) {
	status := 200
	h := newRouter(t, &status)

	if w := serve(h, "GET", "/healthz", nil); w.Code != 200 {
		t.Fatalf("healthz %d", w.Code)
	}
	if w := serve(h, "GET", "/readyz", nil); w.Code != 200 {
		t.Fatalf("readyz healthy: %d", w.Code)
	}
	status = 500 // Hasura down: liveness must stay green, readiness must go red
	if w := serve(h, "GET", "/healthz", nil); w.Code != 200 {
		t.Fatalf("healthz must not depend on Hasura: %d", w.Code)
	}
	if w := serve(h, "GET", "/readyz", nil); w.Code != 503 {
		t.Fatalf("readyz with Hasura down: %d", w.Code)
	}
}

func TestRequestID(t *testing.T) {
	status := 200
	h := newRouter(t, &status)

	if id := serve(h, "GET", "/healthz", nil).Header().Get("X-Request-ID"); len(id) < 8 {
		t.Fatalf("no generated id: %q", id)
	}
	if id := serve(h, "GET", "/healthz", map[string]string{"X-Request-ID": "abc-123"}).Header().Get("X-Request-ID"); id != "abc-123" {
		t.Fatalf("safe inbound id not propagated: %q", id)
	}
	if id := serve(h, "GET", "/healthz", map[string]string{"X-Request-ID": "bad id\nfake log line"}).Header().Get("X-Request-ID"); id == "" || strings.ContainsAny(id, " \n") {
		t.Fatalf("unsafe inbound id must be replaced: %q", id)
	}
}

func TestCORS(t *testing.T) {
	status := 200
	h := newRouter(t, &status, "https://app.example.com")

	preflight := func(origin string) *httptest.ResponseRecorder {
		return serve(h, "OPTIONS", "/login", map[string]string{
			"Origin":                         origin,
			"Access-Control-Request-Method":  "POST",
			"Access-Control-Request-Headers": "content-type",
		})
	}
	w := preflight("https://app.example.com")
	if w.Header().Get("Access-Control-Allow-Origin") != "https://app.example.com" || w.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("allowed origin not granted: %v", w.Header())
	}
	if w := preflight("https://evil.example"); w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("disallowed origin granted: %v", w.Header())
	}

	// With no origins configured, CORS headers are never emitted.
	h2 := newRouter(t, &status)
	w = serve(h2, "OPTIONS", "/login", map[string]string{"Origin": "https://app.example.com", "Access-Control-Request-Method": "POST"})
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("CORS must be off by default")
	}
}
