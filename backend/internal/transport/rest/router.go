// Package rest is the HTTP transport: routing, request parsing and mapping domain
// results and errors to responses. It contains no business rules; those live in the
// service packages, which it reaches through the small interfaces below.
package rest

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"food-recipe/internal/domain"
	"food-recipe/internal/service/auth"
	"food-recipe/internal/service/notification"
	"food-recipe/internal/service/payment"
	"food-recipe/internal/service/recipe"
	"food-recipe/internal/transport/rest/apierror"
	"food-recipe/internal/transport/rest/middleware"

	"github.com/gin-gonic/gin"
)

// What the handlers need from each service. The concrete services satisfy these.

type AuthService interface {
	Register(ctx context.Context, in auth.RegisterInput) error
	Login(ctx context.Context, email, password string) (auth.Session, error)
	Refresh(ctx context.Context, refreshToken string) (auth.Session, error)
	Logout(ctx context.Context, refreshToken string) error
	ForgotPassword(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, resetToken, newPassword string) error
	PurgeExpiredTokens(ctx context.Context) (int, error)
}

type PaymentService interface {
	StartPurchase(ctx context.Context, userID string, recipeID int) (payment.Started, error)
	VerifyForUser(ctx context.Context, userID, txRef string) (domain.PurchaseStatus, error)
	Finalize(ctx context.Context, txRef string) (domain.PurchaseStatus, error)
	VerifyWebhook(body []byte, headers http.Header) bool
}

type RecipeService interface {
	DeleteImage(ctx context.Context, userID string, recipeID, imageID int) error
	DeleteRecipe(ctx context.Context, userID string, recipeID int) error
	AddImage(ctx context.Context, userID string, recipeID int, up recipe.Upload) (domain.RecipeImage, error)
}

type NotificationService interface {
	Welcome(ctx context.Context, name, email string) error
	PurchaseCompleted(ctx context.Context, c notification.PurchaseChange) (sent bool, err error)
}

// Pinger reports whether the persistence layer is reachable (for /readyz).
type Pinger interface {
	Ping(ctx context.Context) error
}

// Deps is everything the HTTP layer needs, wired up in the composition root.
type Deps struct {
	Auth          AuthService
	Payments      PaymentService
	Recipes       RecipeService
	Notifications NotificationService
	Ready         Pinger
}

// Options are the transport-level settings.
type Options struct {
	// TrustedProxies are the proxy addresses whose X-Forwarded-For is believed. Without
	// this Gin would trust it from anyone, letting clients spoof their IP and defeat
	// rate limiting.
	TrustedProxies []string
	// HasuraWebhookSecret authenticates Hasura event-trigger calls.
	HasuraWebhookSecret string
}

// Server holds the handlers' dependencies.
type Server struct {
	deps Deps
}

// APIPrefix is the base path of every versioned route.
const APIPrefix = "/api/v1"

func NewRouter(opts Options, deps Deps) (http.Handler, error) {
	s := &Server{deps: deps}
	router := gin.New()
	router.Use(middleware.RequestID(), middleware.RequestLogger(), gin.CustomRecovery(recoverPanic))
	router.NoRoute(notFoundHandler)
	router.NoMethod(methodNotAllowedHandler)
	router.HandleMethodNotAllowed = true
	router.MaxMultipartMemory = 8 << 20
	if err := router.SetTrustedProxies(opts.TrustedProxies); err != nil {
		return nil, fmt.Errorf("invalid trusted proxies: %w", err)
	}

	// Operational probes (unversioned). Liveness: the process is up. Readiness: its
	// dependency (the database layer) is reachable.
	router.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	router.GET("/readyz", func(c *gin.Context) {
		if err := s.deps.Ready.Ping(c.Request.Context()); err != nil {
			slog.Warn("readiness check failed", "error", err)
			apierror.Write(c, http.StatusServiceUnavailable, apierror.ServiceUnavailable, "Dependency unavailable")
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	v1 := router.Group(APIPrefix)

	// Callers other than browsers: each authenticates itself.
	webhooks := v1.Group("/webhooks")
	webhooks.POST("/chapa", s.chapaWebhook) // HMAC signature, checked in the handler
	hasura := webhooks.Group("/hasura", middleware.RequireWebhookSecret(opts.HasuraWebhookSecret))
	hasura.POST("/user-registered", s.userRegisteredWebhook)
	hasura.POST("/purchase-confirmed", s.purchaseConfirmedWebhook)
	hasura.POST("/cleanup-expired-tokens", s.cleanupExpiredTokensWebhook)

	// Hasura actions: the GraphQL mutations login, upload_recipe_image, ... are handled here.
	// Hasura calls these with the shared secret and tells us who the caller is.
	s.registerActions(router, opts)

	return router, nil
}
