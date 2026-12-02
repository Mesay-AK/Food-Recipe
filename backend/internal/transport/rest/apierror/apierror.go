// Package apierror defines the one error response format used by every endpoint and
// middleware:
//
//	{"error": {"code": "email_taken", "message": "email already registered", "request_id": "ab12..."}}
//
// Clients branch on `code` (stable, machine-readable); `message` is for humans and may
// change; `request_id` matches the server log line and the X-Request-ID header.
package apierror

import "github.com/gin-gonic/gin"

// Stable error codes.
const (
	InvalidRequest      = "invalid_request" // malformed or incomplete body/params
	InvalidInput        = "invalid_input"   // well-formed but rejected by a rule
	InvalidImage        = "invalid_image"
	PayloadTooLarge     = "payload_too_large"
	Unauthorized        = "unauthorized"
	InvalidCredentials  = "invalid_credentials"
	InvalidRefreshToken = "invalid_refresh_token"
	InvalidResetToken   = "invalid_reset_token"
	Forbidden           = "forbidden"
	NotFound            = "not_found"
	MethodNotAllowed    = "method_not_allowed"
	EmailTaken          = "email_taken"
	NotForSale          = "not_for_sale"
	OwnRecipe           = "own_recipe"
	AlreadyPurchased    = "already_purchased"
	PaymentMismatch     = "payment_mismatch"
	PaymentProvider     = "payment_provider_error"
	TooManyRequests     = "too_many_requests"
	InvalidSignature    = "invalid_signature"
	Internal            = "internal_error"
	ServiceUnavailable  = "service_unavailable"
)

type Detail struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

type Body struct {
	Error Detail `json:"error"`
}

// Write aborts the request with the standard error body.
func Write(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, Body{Error: Detail{
		Code:      code,
		Message:   message,
		RequestID: c.Writer.Header().Get("X-Request-ID"), // set by the RequestID middleware
	}})
}
