package rest

import (
	"net/http"
	"time"

	"food-recipe/internal/domain"
	"food-recipe/internal/service/notification"
	"food-recipe/internal/transport/rest/apierror"

	"github.com/gin-gonic/gin"
)

// Payloads of Hasura event triggers (https://hasura.io/docs/latest/event-triggers/payload/).
// A database event carries the row's columns, not names or addresses, so handlers look up
// whatever else they need.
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

type purchaseRow struct {
	UserID    string    `json:"user_id"`
	RecipeID  int       `json:"recipe_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type purchaseStatusEvent struct {
	Event struct {
		Data struct {
			Old purchaseRow `json:"old"`
			New purchaseRow `json:"new"`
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
	var ev purchaseStatusEvent
	if err := bindJSON(c, &ev); err != nil {
		badRequest(c, err, "Invalid payload")
		return
	}
	d := ev.Event.Data
	sent, err := s.deps.Notifications.PurchaseCompleted(c.Request.Context(), notification.PurchaseChange{
		UserID: d.New.UserID, RecipeID: d.New.RecipeID,
		From: domain.PurchaseStatus(d.Old.Status), To: domain.PurchaseStatus(d.New.Status), At: d.New.CreatedAt,
	})
	switch {
	case err != nil:
		// 5xx so Hasura retries (the lookup or the mail server may be briefly down).
		respondError(c, err, withFallback(http.StatusInternalServerError, apierror.Internal, "Failed to send email"))
	case !sent:
		c.JSON(http.StatusOK, gin.H{"message": "Purchase not newly completed, no email sent"})
	default:
		c.JSON(http.StatusOK, gin.H{"message": "Purchase confirmation email sent successfully"})
	}
}

// cleanupExpiredTokensWebhook is called by a Hasura scheduled (cron) trigger.
func (s *Server) cleanupExpiredTokensWebhook(c *gin.Context) {
	n, err := s.deps.Auth.PurgeExpiredTokens(c.Request.Context())
	if err != nil {
		respondError(c, err, withFallback(http.StatusInternalServerError, apierror.Internal, "Cleanup failed"))
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": n})
}
