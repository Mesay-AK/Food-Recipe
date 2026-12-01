package routes

import (
	"food-recipe/cmd/controller"
	"food-recipe/config"
	"food-recipe/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(cfg *config.Config) *gin.Engine {
	router := gin.Default()
	router.MaxMultipartMemory = 8 << 20

	// Public
	router.POST("/register", controller.RegisterUser)
	router.POST("/login", controller.LoginUser)
	router.POST("/refresh-token", controller.RefreshToken)
	router.POST("/auth/forgot-password", controller.ForgotPassword)
	router.POST("/auth/reset-password", controller.ResetPassword)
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
