package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"

	"food-recipe/internal/transport/rest/apierror"

	"github.com/gin-gonic/gin"
)

// RequireWebhookSecret protects endpoints called by Hasura event triggers: the caller
// must send the shared secret in the X-Webhook-Secret header.
func RequireWebhookSecret(secret string) gin.HandlerFunc {
	want := sha256.Sum256([]byte(secret))
	return func(c *gin.Context) {
		got := sha256.Sum256([]byte(c.GetHeader("X-Webhook-Secret")))
		// Hash first so the comparison is constant-time regardless of length.
		if secret == "" || subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			apierror.Write(c, http.StatusUnauthorized, apierror.Unauthorized, "Unauthorized")
			return
		}
		c.Next()
	}
}
