package middleware

import (
	"net/http"
	"strings"

	"food-recipe/internal/domain"

	"food-recipe/internal/transport/rest/apierror"

	"github.com/gin-gonic/gin"
)

// Context keys set by RequireAuth.
const (
	CtxUserID = "user_id"
	CtxRole   = "role"
)

// AccessTokenParser validates access tokens and says who they belong to.
type AccessTokenParser interface {
	ParseAccess(token string) (domain.Principal, error)
}

// RequireAuth rejects requests without a valid "Authorization: Bearer <access token>"
// header and stores the caller's identity in the Gin context.
func RequireAuth(tokens AccessTokenParser) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		scheme, token, ok := strings.Cut(header, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
			apierror.Write(c, http.StatusUnauthorized, apierror.Unauthorized, "Missing or malformed authorization header")
			return
		}

		principal, err := tokens.ParseAccess(strings.TrimSpace(token))
		if err != nil {
			apierror.Write(c, http.StatusUnauthorized, apierror.Unauthorized, "Invalid or expired token")
			return
		}

		c.Set(CtxUserID, principal.UserID)
		c.Set(CtxRole, principal.Role)
		c.Next()
	}
}
