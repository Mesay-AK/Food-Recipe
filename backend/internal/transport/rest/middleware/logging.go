package middleware

import (
	"log/slog"
	"regexp"
	"time"

	"food-recipe/internal/pkg/secret"

	"github.com/gin-gonic/gin"
)

const (
	CtxRequestID    = "request_id"
	requestIDHeader = "X-Request-ID"
)

// Inbound IDs are accepted only if they're short and boring, so they can't be used
// to inject content into logs.
var safeRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// RequestID attaches a request ID (propagating a safe inbound X-Request-ID, else
// generating one) to the context and the response.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(requestIDHeader)
		if !safeRequestID.MatchString(id) {
			id, _ = secret.RandomHex(8)
		}
		c.Set(CtxRequestID, id)
		c.Header(requestIDHeader, id)
		c.Next()
	}
}

// RequestLogger writes one structured log line per request. Query strings are
// deliberately not logged: they can contain tokens (e.g. password reset links).
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		status := c.Writer.Status()
		level := slog.LevelInfo
		switch {
		case status >= 500:
			level = slog.LevelError
		case status >= 400:
			level = slog.LevelWarn
		}
		slog.LogAttrs(c.Request.Context(), level, "request",
			slog.String("request_id", c.GetString(CtxRequestID)),
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", status),
			slog.Duration("duration", time.Since(start)),
			slog.String("client_ip", c.ClientIP()),
			slog.String("user_id", c.GetString(CtxUserID)),
		)
	}
}
