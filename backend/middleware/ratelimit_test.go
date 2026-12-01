package middleware

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	_ = r.SetTrustedProxies(nil)
	r.POST("/x", RateLimit(time.Hour, 3), func(c *gin.Context) { c.Status(200) })

	call := func(ip, xff string) (int, string) {
		req := httptest.NewRequest("POST", "/x", nil)
		req.RemoteAddr = ip + ":1234"
		if xff != "" {
			req.Header.Set("X-Forwarded-For", xff)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code, w.Header().Get("Retry-After")
	}

	for i := 0; i < 3; i++ {
		if code, _ := call("1.1.1.1", ""); code != 200 {
			t.Fatalf("request %d within burst got %d", i, code)
		}
	}
	if code, retry := call("1.1.1.1", ""); code != 429 || retry == "" {
		t.Fatalf("over burst: %d retry=%q", code, retry)
	}
	if code, _ := call("2.2.2.2", ""); code != 200 {
		t.Fatalf("other IP must be unaffected, got %d", code)
	}
	// Spoofed X-Forwarded-For must not give a fresh bucket.
	if code, _ := call("1.1.1.1", "9.9.9.9"); code != 429 {
		t.Fatalf("XFF spoofing bypassed limiter: %d", code)
	}
}
