package rest

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"food-recipe/internal/domain"
	"food-recipe/internal/transport/rest/apierror"

	"github.com/gin-gonic/gin"
)

// chapaWebhook receives Chapa's payment notifications. The body is only used to learn
// which tx_ref to look at; the outcome always comes from asking Chapa.
func (s *Server) chapaWebhook(c *gin.Context) {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	if err != nil {
		badRequest(c, err, "Invalid payload")
		return
	}
	if !s.deps.Payments.VerifyWebhook(body, c.Request.Header) {
		apierror.Write(c, http.StatusUnauthorized, apierror.InvalidSignature, "Invalid signature")
		return
	}
	var payload struct {
		TxRef string `json:"tx_ref"`
	}
	if err := json.Unmarshal(body, &payload); err != nil || payload.TxRef == "" {
		apierror.Write(c, http.StatusBadRequest, apierror.InvalidRequest, "Invalid payload")
		return
	}

	if _, err := s.deps.Payments.Finalize(c.Request.Context(), payload.TxRef); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusOK, gin.H{"message": "Unknown reference, ignored"})
			return
		}
		// Always 5xx for failures (including an amount mismatch) so Chapa retries.
		if errors.Is(err, domain.ErrAmountMismatch) {
			slog.WarnContext(c.Request.Context(), "chapa webhook: amount mismatch", "tx_ref", payload.TxRef)
			apierror.Write(c, http.StatusInternalServerError, apierror.PaymentMismatch, "Paid amount does not match the purchase")
			return
		}
		respondError(c, err, withFallback(http.StatusInternalServerError, apierror.Internal, "Error processing payment"))
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Webhook processed successfully"})
}
