package routes

import (
	"log"
	"log/slog"
	"net/http"
	"time"

	"food-recipe/cmd/controller"
	"food-recipe/config"
	"food-recipe/database"
	"food-recipe/middleware"
	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(cfg *config.Config) *gin.Engine {
	router := gin.New()
	router.Use(middleware.RequestID(), middleware.RequestLogger(), gin.Recovery())
	router.MaxMultipartMemory = 8 << 20

	// Without this Gin trusts X-Forwarded-For from anyone, which lets clients spoof
	// their IP and defeat rate limiting.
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
		if err := database.Ping(); err != nil {
			slog.Warn("readiness check failed", "error", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	// Public, rate limited per client IP.
	router.POST("/register", middleware.RateLimit(2*time.Minute, 5), controller.RegisterUser)
	router.POST("/login", middleware.RateLimit(12*time.Second, 5), controller.LoginUser)
	router.POST("/refresh-token", middleware.RateLimit(2*time.Second, 10), controller.RefreshToken)
	router.POST("/auth/forgot-password", middleware.RateLimit(20*time.Minute, 3), controller.ForgotPassword)
	router.POST("/auth/reset-password", middleware.RateLimit(time.Minute, 5), controller.ResetPassword)
	router.POST("/auth/logout", controller.Logout)

	// Called by Chapa; authenticated by HMAC signature inside the handler.
	router.POST("/webhooks", controller.Webhooks)

	// Called by Hasura event triggers; authenticated by shared secret.
	hasura := router.Group("/webhook", middleware.RequireWebhookSecret(cfg.HasuraWebhookSecret))
	hasura.POST("/user-registered", controller.UserRegisteredWebhook)
	hasura.POST("/purchase-confirmed", controller.PurchaseConfirmedWebhook)

	// Authenticated users
	authed := router.Group("/", middleware.RequireAuth())
	authed.POST("/payments/initiate", controller.InitiatePayment)
	authed.POST("/payments/verify/:tx_ref", controller.VerifyPayment)
	authed.POST("/recipes", controller.UploadRecipeImage)
	authed.DELETE("/recipe-images/:image_id", controller.DeleteRecipeImage)
	authed.PUT("/recipe-images/:recipe_id/featured/:new_featured_id", controller.UpdateFeaturedImage)

	return router
}
