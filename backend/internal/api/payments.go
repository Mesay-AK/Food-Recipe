package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"food-recipe/internal/database"
	"food-recipe/internal/middleware"
	"food-recipe/internal/models"
	"food-recipe/internal/payments"

	"github.com/gin-gonic/gin"
)

// initiatePayment starts a purchase of a recipe for the authenticated user.
func (s *Server) initiatePayment(c *gin.Context) {
	var req models.InitiatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "recipe_id is required"})
		return
	}

	ctx := c.Request.Context()
	checkoutURL, err := s.deps.Payments.StartPurchase(ctx, c.GetString(middleware.CtxUserID), req.RecipeID)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{"checkout_url": checkoutURL})
	case errors.Is(err, database.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Recipe not found"})
	case errors.Is(err, payments.ErrNotForSale), errors.Is(err, payments.ErrOwnRecipe):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, payments.ErrAlreadyPurchased):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		slog.ErrorContext(ctx, "initiate payment failed", "error", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "Could not start payment"})
	}
}

// verifyPayment lets the buyer confirm their own purchase after returning from Chapa.
func (s *Server) verifyPayment(c *gin.Context) {
	ctx := c.Request.Context()
	status, err := s.deps.Payments.VerifyForUser(ctx, c.GetString(middleware.CtxUserID), c.Param("tx_ref"))
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{"status": status})
	case errors.Is(err, database.ErrNotFound):
		// Same answer for "missing" and "not yours" so references can't be probed.
		c.JSON(http.StatusNotFound, gin.H{"error": "Purchase not found"})
	default:
		slog.ErrorContext(ctx, "verify payment failed", "tx_ref", c.Param("tx_ref"), "error", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "Could not verify payment"})
	}
}

// chapaWebhook receives Chapa's payment notifications. The body is only used to learn
// which tx_ref to look at; the outcome always comes from Chapa's verify API.
func (s *Server) chapaWebhook(c *gin.Context) {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid payload"})
		return
	}
	if !s.deps.Payments.VerifyWebhookSignature(body, c.Request.Header) {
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
		if errors.Is(err, database.ErrNotFound) {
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
