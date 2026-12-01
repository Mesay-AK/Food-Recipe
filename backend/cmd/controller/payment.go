package controller

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"food-recipe/database"
	"food-recipe/middleware"
	"food-recipe/models"
	"food-recipe/payments"

	"github.com/gin-gonic/gin"
)

// InitiatePayment starts a purchase of a recipe for the authenticated user.
func InitiatePayment(c *gin.Context) {
	var req models.InitiatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "recipe_id is required"})
		return
	}

	checkoutURL, err := payments.StartPurchase(c.GetString(middleware.CtxUserID), req.RecipeID)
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
		log.Printf("initiate payment: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "Could not start payment"})
	}
}

// VerifyPayment lets the buyer confirm their own purchase after returning from Chapa.
func VerifyPayment(c *gin.Context) {
	txRef := c.Param("tx_ref")

	purchase, err := database.GetPurchaseByTxRef(txRef)
	if err != nil || purchase.UserID != c.GetString(middleware.CtxUserID) {
		// Same answer for "missing" and "not yours" so references can't be probed.
		c.JSON(http.StatusNotFound, gin.H{"error": "Purchase not found"})
		return
	}

	status, err := payments.Finalize(txRef)
	if err != nil {
		log.Printf("verify payment %s: %v", txRef, err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "Could not verify payment"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": status})
}

// Webhooks receives Chapa's payment notifications. The body is only used to learn
// which tx_ref to look at; the outcome always comes from Chapa's verify API.
func Webhooks(c *gin.Context) {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid payload"})
		return
	}
	if !payments.VerifyWebhookSignature(body, c.Request.Header) {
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

	if _, err := payments.Finalize(payload.TxRef); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			c.JSON(http.StatusOK, gin.H{"message": "Unknown reference, ignored"})
			return
		}
		log.Printf("webhook %s: %v", payload.TxRef, err)
		// 5xx so Chapa retries transient failures.
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Error processing payment"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Webhook processed successfully"})
}
