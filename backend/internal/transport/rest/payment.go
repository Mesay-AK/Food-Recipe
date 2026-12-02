package rest

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"food-recipe/internal/domain"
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
	if !bindJSON(c, &req) {
		fail(c, http.StatusBadRequest, "recipe_id is required")
		return
	}
	checkoutURL, err := s.deps.Payments.StartPurchase(c.Request.Context(), c.GetString(middleware.CtxUserID), req.RecipeID)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{"checkout_url": checkoutURL})
	case errors.Is(err, domain.ErrNotFound):
		fail(c, http.StatusNotFound, "Recipe not found")
	case errors.Is(err, domain.ErrNotForSale), errors.Is(err, domain.ErrOwnRecipe):
		fail(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrAlreadyPurchased):
		fail(c, http.StatusConflict, err.Error())
	default:
		serverError(c, http.StatusBadGateway, "Could not start payment", "initiate payment failed", err)
	}
}

// verifyPayment lets the buyer confirm their own purchase after returning from the
// payment page.
func (s *Server) verifyPayment(c *gin.Context) {
	txRef := c.Param("tx_ref")
	status, err := s.deps.Payments.VerifyForUser(c.Request.Context(), c.GetString(middleware.CtxUserID), txRef)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{"status": status})
	case errors.Is(err, domain.ErrNotFound):
		// Same answer for "missing" and "not yours" so references can't be probed.
		fail(c, http.StatusNotFound, "Purchase not found")
	default:
		serverError(c, http.StatusBadGateway, "Could not verify payment", "verify payment failed", err, "tx_ref", txRef)
	}
}

// chapaWebhook receives Chapa's payment notifications. The body is only used to learn
// which tx_ref to look at; the outcome always comes from asking Chapa.
func (s *Server) chapaWebhook(c *gin.Context) {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid payload"})
		return
	}
	if !s.deps.Payments.VerifyWebhook(body, c.Request.Header) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid signature"})
		return
	}
	var payload struct {
		TxRef string `json:"tx_ref"`
	}
	if err := json.Unmarshal(body, &payload); err != nil || payload.TxRef == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid payload"})
		return
	}

	ctx := c.Request.Context()
	if _, err := s.deps.Payments.Finalize(ctx, payload.TxRef); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusOK, gin.H{"message": "Unknown reference, ignored"})
			return
		}
		slog.ErrorContext(ctx, "chapa webhook failed", "tx_ref", payload.TxRef, "error", err)
		// 5xx so Chapa retries transient failures.
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Error processing payment"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Webhook processed successfully"})
}
