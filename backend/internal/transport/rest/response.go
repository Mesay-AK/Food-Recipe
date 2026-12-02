package rest

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// maxJSONBody caps ordinary request bodies so a client can't make us buffer gigabytes.
const maxJSONBody = 1 << 20

// bindJSON decodes the body into dst, enforcing the size cap and the `binding` tags.
func bindJSON(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBody)
	return c.ShouldBindJSON(dst) == nil
}

func fail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

// serverError logs the real cause and answers with a generic message, so internals
// never reach the client.
func serverError(c *gin.Context, status int, message, logMsg string, err error, attrs ...any) {
	slog.ErrorContext(c.Request.Context(), logMsg, append(attrs, "error", err)...)
	fail(c, status, message)
}

// detached runs fn in the background with its own deadline. The request context is
// cancelled as soon as the response is written, so it is detached (keeping its values).
func detached(ctx context.Context, timeout time.Duration, name string, fn func(ctx context.Context) error) {
	bg := context.WithoutCancel(ctx)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("background task panicked", "task", name, "panic", r)
			}
		}()
		ctx, cancel := context.WithTimeout(bg, timeout)
		defer cancel()
		if err := fn(ctx); err != nil {
			slog.Error("background task failed", "task", name, "error", err)
		}
	}()
}
