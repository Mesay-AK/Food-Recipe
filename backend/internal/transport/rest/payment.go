package rest

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"food-recipe/internal/domain"
	"food-recipe/internal/transport/rest/apierror"
	"food-recipe/internal/transport/rest/middleware"

	"github.com/gin-gonic/gin"
)

type initiatePaymentRequest struct {
	RecipeID int `json:"recipe_id" binding:"required,gt=0"`
}

// initiatePayment starts a purchase of a recipe for the authenticated user. Price, buyer
// and payment reference are all decided server-side.
func (s *Server) initiatePayment(c *gin.Context) {
	var req initiatePaymentRequest
	if err := bindJSON(c, &req); err != nil {
		badRequest(c, err, "recipe_id is required")
		return
	}
	started, err := s.deps.Payments.StartPurchase(c.Request.Context(), c.GetString(middleware.CtxUserID), req.RecipeID)
	if err != nil {
		respondError(c, err,
			withNotFound("Recipe not found"),
			withFallback(http.StatusBadGateway, apierror.PaymentProvider, "Could not start payment"))
		return
	}
	c.JSON(http.StatusOK, gin.H{"checkout_url": started.CheckoutURL, "tx_ref": started.TxRef})
}

// verifyPayment lets the buyer confirm their own purchase after returning from the
// payment page. A missing and a foreign reference both read as 404 so references can't
// be probed.
func (s *Server) verifyPayment(c *gin.Context) {
	status, err := s.deps.Payments.VerifyForUser(c.Request.Context(), c.GetString(middleware.CtxUserID), c.Param("tx_ref"))
	if err != nil {
		respondError(c, err,
			withNotFound("Purchase not found"),
			withFallback(http.StatusBadGateway, apierror.PaymentProvider, "Could not verify payment"))
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": status})
}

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
