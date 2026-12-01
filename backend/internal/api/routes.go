// Package api is the HTTP layer: routing, request parsing and response mapping. All
// business rules live in the service packages it calls.
package api

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"time"

	"food-recipe/internal/auth"
	"food-recipe/internal/config"
	"food-recipe/internal/middleware"
	"food-recipe/internal/payments"
	"food-recipe/internal/recipes"
	"food-recipe/internal/token"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Mailer sends the transactional emails triggered by Hasura event webhooks.
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

// Pinger reports whether the database layer is reachable (for /readyz).
type Pinger interface {
	Ping(ctx context.Context) error
}

// Deps is everything the HTTP layer needs, wired up in main.
type Deps struct {
	Auth     *auth.Service
	Payments *payments.Service
	Recipes  *recipes.Service
	Tokens   *token.Manager
	Mailer   Mailer
	DB       Pinger
}

type Server struct {
	deps Deps
}

func NewRouter(cfg *config.Config, deps Deps) *gin.Engine {
	s := &Server{deps: deps}

	router := gin.New()
	router.Use(middleware.RequestID(), middleware.RequestLogger(), gin.Recovery())
	router.MaxMultipartMemory = 8 << 20

	// Without this Gin trusts X-Forwarded-For from anyone, which lets clients spoof their
	// IP and defeat rate limiting.
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatalf("invalid TRUSTED_PROXIES: %v", err)
	}

	if len(cfg.CORSAllowedOrigins) > 0 {
		router.Use(cors.New(cors.Config{
			AllowOrigins:     cfg.CORSAllowedOrigins,
			AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowHeaders:     []string{"Authorization", "Content-Type", "X-Request-ID"},
			ExposeHeaders:    []string{"X-Request-ID", "Retry-After"},
			AllowCredentials: true, // the refresh token travels in a cookie
			MaxAge:           12 * time.Hour,
		}))
	}

	// Liveness: the process is up. Readiness: its dependency (Hasura) is reachable.
	router.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	router.GET("/readyz", func(c *gin.Context) {
		if err := s.deps.DB.Ping(c.Request.Context()); err != nil {
			slog.Warn("readiness check failed", "error", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	// Public, rate limited per client IP.
	router.POST("/register", middleware.RateLimit(2*time.Minute, 5), s.register)
	router.POST("/login", middleware.RateLimit(12*time.Second, 5), s.login)
	router.POST("/refresh-token", middleware.RateLimit(2*time.Second, 10), s.refreshToken)
	router.POST("/auth/forgot-password", middleware.RateLimit(20*time.Minute, 3), s.forgotPassword)
	router.POST("/auth/reset-password", middleware.RateLimit(time.Minute, 5), s.resetPassword)
	router.POST("/auth/logout", s.logout)

	// Called by Chapa; authenticated by HMAC signature inside the handler.
	router.POST("/webhooks", s.chapaWebhook)

	// Called by Hasura event triggers; authenticated by shared secret.
	hasura := router.Group("/webhook", middleware.RequireWebhookSecret(cfg.HasuraWebhookSecret))
	hasura.POST("/user-registered", s.userRegisteredWebhook)
	hasura.POST("/purchase-confirmed", s.purchaseConfirmedWebhook)

	// Authenticated users
	authed := router.Group("/", middleware.RequireAuth(deps.Tokens))
	authed.POST("/payments/initiate", s.initiatePayment)
	authed.POST("/payments/verify/:tx_ref", s.verifyPayment)
	authed.POST("/recipes", s.createRecipe)
	authed.DELETE("/recipe-images/:image_id", s.deleteRecipeImage)
	authed.PUT("/recipe-images/:recipe_id/featured/:new_featured_id", s.updateFeaturedImage)

	return router
}
