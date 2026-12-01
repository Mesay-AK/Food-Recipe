package middleware

import (
	"net/http"
	"strings"

	"food-recipe/internal/models"

	"github.com/gin-gonic/gin"
)

// Context keys set by RequireAuth.
const (
	CtxUserID = "user_id"
	CtxRole   = "role"
)

// AccessTokenParser validates access tokens. *token.Manager satisfies it.
type AccessTokenParser interface {
	ParseAccess(token string) (*models.Claims, error)
}

// RequireAuth rejects requests without a valid "Authorization: Bearer <access token>"
// header and stores the caller's identity in the Gin context.
func RequireAuth(tokens AccessTokenParser) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		scheme, token, ok := strings.Cut(header, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or malformed authorization header"})
			return
		}

		claims, err := tokens.ParseAccess(strings.TrimSpace(token))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		c.Set(CtxUserID, claims.HasuraClaims.UserID)
		c.Set(CtxRole, claims.HasuraClaims.Role)
		c.Next()
	}
}
