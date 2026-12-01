package api

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Payloads of Hasura event triggers (https://hasura.io/docs/latest/event-triggers/payload/).
type userRegisteredPayload struct {
	Event struct {
		Data struct {
			New struct {
				Email string `json:"email"`
				Name  string `json:"name"`
			} `json:"new"`
		} `json:"data"`
	} `json:"event"`
}

type purchaseConfirmedPayload struct {
	Event struct {
		Data struct {
			New struct {
				Email        string `json:"email"`
				Status       string `json:"status"`
				RecipeName   string `json:"recipe_name"`
				PurchaseDate string `json:"purchase_date"`
			} `json:"new"`
		} `json:"data"`
	} `json:"event"`
}

func (s *Server) userRegisteredWebhook(c *gin.Context) {
	var payload userRegisteredPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}
	user := payload.Event.Data.New

	body := fmt.Sprintf("Hello %s,\n\nWelcome to Food Recipe! We're excited to have you.\n\nBest,\nThe Food Recipe Team", user.Name)
	if err := s.deps.Mailer.Send(c.Request.Context(), user.Email, "Welcome to Food Recipe!", body); err != nil {
		slog.ErrorContext(c.Request.Context(), "welcome email failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send email"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Welcome email sent successfully"})
}

func (s *Server) purchaseConfirmedWebhook(c *gin.Context) {
	var payload purchaseConfirmedPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}
	purchase := payload.Event.Data.New

	// Only confirm completed purchases (a pending row must not trigger a "thank you").
	if purchase.Status != "" && purchase.Status != "success" {
		c.JSON(http.StatusOK, gin.H{"message": "Purchase not completed, no email sent"})
		return
	}

	body := fmt.Sprintf("Hello,\n\nThank you for purchasing '%s' on %s.\n\nEnjoy your meal!\n\nBest,\nThe Food Recipe Team", purchase.RecipeName, purchase.PurchaseDate)
	if err := s.deps.Mailer.Send(c.Request.Context(), purchase.Email, "Your Recipe Purchase Confirmation", body); err != nil {
		slog.ErrorContext(c.Request.Context(), "purchase email failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send email"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Purchase confirmation email sent successfully"})
}
