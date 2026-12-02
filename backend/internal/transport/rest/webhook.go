package rest

import (
	"net/http"

	"food-recipe/internal/domain"
	"food-recipe/internal/service/notification"
	"food-recipe/internal/transport/rest/apierror"

	"github.com/gin-gonic/gin"
)

// Payloads of Hasura event triggers (https://hasura.io/docs/latest/event-triggers/payload/).
type userRegisteredEvent struct {
	Event struct {
		Data struct {
			New struct {
				Email string `json:"email"`
				Name  string `json:"name"`
			} `json:"new"`
		} `json:"data"`
	} `json:"event"`
}

type purchaseConfirmedEvent struct {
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
	var ev userRegisteredEvent
	if err := bindJSON(c, &ev); err != nil {
		badRequest(c, err, "Invalid payload")
		return
	}
	user := ev.Event.Data.New
	if err := s.deps.Notifications.Welcome(c.Request.Context(), user.Name, user.Email); err != nil {
		// 5xx so Hasura retries the event.
		respondError(c, err, withFallback(http.StatusInternalServerError, apierror.Internal, "Failed to send email"))
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Welcome email sent successfully"})
}

func (s *Server) purchaseConfirmedWebhook(c *gin.Context) {
	var ev purchaseConfirmedEvent
	if err := bindJSON(c, &ev); err != nil {
		badRequest(c, err, "Invalid payload")
		return
	}
	p := ev.Event.Data.New
	sent, err := s.deps.Notifications.PurchaseConfirmed(c.Request.Context(), notification.PurchaseReceipt{
		Email: p.Email, Status: domain.PurchaseStatus(p.Status), RecipeName: p.RecipeName, Date: p.PurchaseDate,
	})
	switch {
	case err != nil:
		respondError(c, err, withFallback(http.StatusInternalServerError, apierror.Internal, "Failed to send email"))
	case !sent:
		c.JSON(http.StatusOK, gin.H{"message": "Purchase not completed, no email sent"})
	default:
		c.JSON(http.StatusOK, gin.H{"message": "Purchase confirmation email sent successfully"})
	}
}
