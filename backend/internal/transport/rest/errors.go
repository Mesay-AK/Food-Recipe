package rest

import (
	"errors"
	"log/slog"
	"net/http"

	"food-recipe/internal/domain"
	"food-recipe/internal/transport/rest/apierror"

	"github.com/gin-gonic/gin"
)

// rule maps one domain error to its HTTP representation.
type rule struct {
	target  error
	status  int
	code    string
	message string // used when the error carries no client-safe detail
}

// rules is the single place where domain errors become HTTP statuses and codes. The
// first matching rule wins. Anything that matches nothing is an internal error: its
// text is logged, never sent.
var rules = []rule{
	{domain.ErrInvalidInput, http.StatusBadRequest, apierror.InvalidInput, "Invalid input"},
	{domain.ErrInvalidImage, http.StatusBadRequest, apierror.InvalidImage, "Invalid image"},
	{domain.ErrInvalidCredentials, http.StatusUnauthorized, apierror.InvalidCredentials, "Invalid email or password"},
	{domain.ErrInvalidRefreshToken, http.StatusUnauthorized, apierror.InvalidRefreshToken, "Invalid refresh token"},
	{domain.ErrInvalidResetToken, http.StatusBadRequest, apierror.InvalidResetToken, "Invalid or expired reset token"},
	{domain.ErrUserNotFound, http.StatusUnauthorized, apierror.Unauthorized, "Account not found"},
	{domain.ErrEmailTaken, http.StatusConflict, apierror.EmailTaken, "Email already registered"},
	{domain.ErrForbidden, http.StatusForbidden, apierror.Forbidden, "You do not own this resource"},
	{domain.ErrNotFound, http.StatusNotFound, apierror.NotFound, "Not found"},
	{domain.ErrNotForSale, http.StatusBadRequest, apierror.NotForSale, "Recipe is not for sale"},
	{domain.ErrOwnRecipe, http.StatusBadRequest, apierror.OwnRecipe, "You cannot buy your own recipe"},
	{domain.ErrAlreadyPurchased, http.StatusConflict, apierror.AlreadyPurchased, "Recipe already purchased"},
	{domain.ErrAmountMismatch, http.StatusBadGateway, apierror.PaymentMismatch, "Paid amount does not match the purchase"},
}

type errConfig struct {
	notFound string
	fallback *rule
}

// ErrorOption tunes how one error is rendered.
type ErrorOption func(*errConfig)

// withNotFound words the 404 for the resource the endpoint is about.
func withNotFound(message string) ErrorOption {
	return func(c *errConfig) { c.notFound = message }
}

// withFallback changes the status/code/message for errors that match no rule (e.g. a
// failing payment provider is a 502, not a 500).
func withFallback(status int, code, message string) ErrorOption {
	return func(c *errConfig) { c.fallback = &rule{status: status, code: code, message: message} }
}

// problemFor decides how err is shown to a client: the matching rule (with the error's
// client-safe detail as the message when it has one), or the internal-error fallback. The
// second result is true for unmapped errors, which the caller must log: their text is never
// sent. REST responses and Hasura action errors both use it, so a domain error means the
// same thing on every surface.
func problemFor(err error, opts ...ErrorOption) (rule, bool) {
	var cfg errConfig
	for _, o := range opts {
		o(&cfg)
	}
	for _, r := range rules {
		if !errors.Is(err, r.target) {
			continue
		}
		if detail := domain.Detail(err); detail != "" {
			r.message = detail
		} else if r.target == domain.ErrNotFound && cfg.notFound != "" {
			r.message = cfg.notFound
		}
		return r, false
	}
	internal := rule{status: http.StatusInternalServerError, code: apierror.Internal, message: "Internal server error"}
	if cfg.fallback != nil {
		internal = *cfg.fallback
	}
	return internal, true
}

// respondError writes the standard error response for err.
func respondError(c *gin.Context, err error, opts ...ErrorOption) {
	r, unexpected := problemFor(err, opts...)
	if unexpected {
		slog.ErrorContext(c.Request.Context(), "request failed",
			"error", err, "method", c.Request.Method, "path", c.FullPath(), "status", r.status)
	}
	apierror.Write(c, r.status, r.code, r.message)
}

// badRequest answers a body or parameter that could not be read. A body over the size
// cap is a 413, anything else a 400 with the endpoint's own wording.
func badRequest(c *gin.Context, err error, message string) {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		apierror.Write(c, http.StatusRequestEntityTooLarge, apierror.PayloadTooLarge, "Request body is too large")
		return
	}
	apierror.Write(c, http.StatusBadRequest, apierror.InvalidRequest, message)
}

// recoverPanic turns a handler panic into the standard 500, logging the panic value.
func recoverPanic(c *gin.Context, recovered any) {
	slog.ErrorContext(c.Request.Context(), "panic recovered", "panic", recovered, "method", c.Request.Method, "path", c.Request.URL.Path)
	apierror.Write(c, http.StatusInternalServerError, apierror.Internal, "Internal server error")
}

func notFoundHandler(c *gin.Context) {
	apierror.Write(c, http.StatusNotFound, apierror.NotFound, "No such route")
}

func methodNotAllowedHandler(c *gin.Context) {
	apierror.Write(c, http.StatusMethodNotAllowed, apierror.MethodNotAllowed, "Method not allowed")
}
