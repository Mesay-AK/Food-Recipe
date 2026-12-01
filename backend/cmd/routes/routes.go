package routes

import (
	"log"
	"time"

	"food-recipe/cmd/controller"
	"food-recipe/config"
	"food-recipe/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(cfg *config.Config) *gin.Engine {
	router := gin.Default()
	router.MaxMultipartMemory = 8 << 20

	// Without this Gin trusts X-Forwarded-For from anyone, which lets clients spoof
	// their IP and defeat rate limiting.
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatalf("invalid TRUSTED_PROXIES: %v", err)
	}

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
