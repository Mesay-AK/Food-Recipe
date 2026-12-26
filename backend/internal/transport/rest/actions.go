package rest

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"food-recipe/internal/domain"
	"food-recipe/internal/service/auth"
	"food-recipe/internal/service/recipe"
	"food-recipe/internal/transport/rest/apierror"
	"food-recipe/internal/transport/rest/middleware"

	"github.com/gin-gonic/gin"
)

// Hasura actions (hasura/metadata/actions.*): custom GraphQL mutations such as `login` and
// `upload_recipe_image` that Hasura forwards to these handlers, so the browser talks to one
// GraphQL endpoint with one JWT while everything that needs a secret stays in this service.
//
// Hasura calls POST /actions/<name> with
//
//	{"action": {"name": ...}, "input": {...}, "session_variables": {"x-hasura-user-id": ...}}
//
// and expects the output object as JSON, or a non-2xx reply with {"message", "code"}. It is
// authenticated by the shared X-Webhook-Secret header, which is what makes the session
// variables trustworthy: only Hasura, having verified the caller's JWT, can send them.

const refreshCookieName = "refresh_token"

// setRefreshCookie / clearing use identical attributes so the browser treats them as the same
// cookie. Hasura forwards the Set-Cookie header to the browser.
func setRefreshCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(refreshCookieName, value, maxAge, "/", "", true, true)
}

const (
	actionBodyLimit   = 1 << 20
	uploadBodyLimit   = 9 << 20 // 5 MB image as base64 is ~6.7 MB, plus the envelope
	userIDSessionVar  = "x-hasura-user-id"
	actionForgotLimit = 45 * time.Second
)

// actionCall is what a handler receives.
type actionCall[In any] struct {
	c      *gin.Context
	UserID string // "" for anonymous callers
	In     In
}

// action adapts a typed handler to Hasura's envelope. With requireUser, callers without a
// user id (anonymous) are refused before the handler runs.
func action[In any](requireUser bool, limit int64, fn func(ctx context.Context, call actionCall[In]) (any, error), errOpts ...ErrorOption) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		var env struct {
			Input            In                `json:"input"`
			SessionVariables map[string]string `json:"session_variables"`
		}
		if err := json.NewDecoder(c.Request.Body).Decode(&env); err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				actionFail(c, http.StatusRequestEntityTooLarge, apierror.PayloadTooLarge, "Request body is too large")
				return
			}
			actionFail(c, http.StatusBadRequest, apierror.InvalidRequest, "Malformed action request")
			return
		}
		user := env.SessionVariables[userIDSessionVar]
		if requireUser && user == "" {
			actionFail(c, http.StatusUnauthorized, apierror.Unauthorized, "You must be signed in")
			return
		}
		out, err := fn(c.Request.Context(), actionCall[In]{c: c, UserID: user, In: env.Input})
		if err != nil {
			actionError(c, err, errOpts...)
			return
		}
		c.JSON(http.StatusOK, out)
	}
}

// actionFail answers in the format Hasura turns into a GraphQL error: the message, and the
// stable code in `extensions.code`.
func actionFail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"message": message, "code": code})
}

func actionError(c *gin.Context, err error, opts ...ErrorOption) {
	r, unexpected := problemFor(err, opts...)
	if unexpected {
		slog.ErrorContext(c.Request.Context(), "action failed", "error", err, "path", c.Request.URL.Path)
	}
	actionFail(c, r.status, r.code, r.message)
}

type message struct {
	Message string `json:"message"`
}

func ok(text string) message { return message{Message: text} }

type (
	loginInput    struct{ Email, Password string }
	registerInput struct{ Name, Email, Password string }
	emailInput    struct{ Email string }
	resetInput    struct{ Token, Password string }
	noInput       struct{}
	uploadInput   struct {
		RecipeID      int    `json:"recipe_id"`
		Filename      string `json:"filename"`
		ContentBase64 string `json:"content_base64"`
	}
	deleteImageInput struct {
		RecipeID int `json:"recipe_id"`
		ImageID  int `json:"image_id"`
	}
	deleteRecipeInput struct {
		RecipeID int `json:"recipe_id"`
	}
	initiatePaymentInput struct {
		RecipeID int `json:"recipe_id"`
	}
	verifyPaymentInput struct {
		TxRef string `json:"tx_ref"`
	}
)

func (s *Server) registerActions(router *gin.Engine, opts Options) {
	g := router.Group("/actions", middleware.RequireWebhookSecret(opts.HasuraWebhookSecret))

	// A refused request must be answered in the action error shape, or Hasura cannot parse it.
	limit := func(every time.Duration, burst int) gin.HandlerFunc {
		return middleware.RateLimit(every, burst, middleware.OnLimited(func(c *gin.Context) {
			actionFail(c, http.StatusTooManyRequests, apierror.TooManyRequests, "Too many requests, try again later")
		}))
	}

	// ---- accounts (public; rate limited per client IP) ----
	g.POST("/login", limit(12*time.Second, 5), action(false, actionBodyLimit, s.actionLogin))
	g.POST("/register", limit(2*time.Minute, 5), action(false, actionBodyLimit, s.actionRegister))
	g.POST("/refresh_token", limit(2*time.Second, 10), action(false, actionBodyLimit, s.actionRefresh))
	g.POST("/logout", action(false, actionBodyLimit, s.actionLogout))
	g.POST("/forgot_password", limit(20*time.Minute, 3), action(false, actionBodyLimit, s.actionForgotPassword))
	g.POST("/reset_password", limit(time.Minute, 5), action(false, actionBodyLimit, s.actionResetPassword))

	// ---- signed-in users ----
	g.POST("/upload_recipe_image", action(true, uploadBodyLimit, s.actionUploadImage, withNotFound("Recipe not found")))
	g.POST("/delete_recipe_image", action(true, actionBodyLimit, s.actionDeleteImage, withNotFound("Image not found in this recipe")))
	g.POST("/delete_recipe", action(true, actionBodyLimit, s.actionDeleteRecipe, withNotFound("Recipe not found")))
	g.POST("/initiate_payment", action(true, actionBodyLimit, s.actionInitiatePayment,
		withNotFound("Recipe not found"),
		withFallback(http.StatusBadGateway, apierror.PaymentProvider, "Could not start payment")))
	g.POST("/verify_payment", action(true, actionBodyLimit, s.actionVerifyPayment,
		withNotFound("Purchase not found"),
		withFallback(http.StatusBadGateway, apierror.PaymentProvider, "Could not verify payment")))
}

// ---- accounts ----

type loginOutput struct {
	AccessToken string `json:"access_token"`
}

func (s *Server) actionLogin(ctx context.Context, call actionCall[loginInput]) (any, error) {
	in := call.In
	if in.Email == "" || in.Password == "" {
		return nil, domain.Invalid("email and password are required")
	}
	sess, err := s.deps.Auth.Login(ctx, in.Email, in.Password)
	if err != nil {
		return nil, err
	}
	// Hasura forwards this Set-Cookie to the browser.
	setRefreshCookie(call.c, sess.RefreshToken, int(time.Until(sess.RefreshExpiresAt).Seconds()))
	return loginOutput{AccessToken: sess.AccessToken}, nil
}

func (s *Server) actionRegister(ctx context.Context, call actionCall[registerInput]) (any, error) {
	in := call.In
	if err := s.deps.Auth.Register(ctx, auth.RegisterInput{Name: in.Name, Email: in.Email, Password: in.Password}); err != nil {
		return nil, err
	}
	return ok("registration complete"), nil
}

func (s *Server) actionRefresh(ctx context.Context, call actionCall[noInput]) (any, error) {
	cookie, err := call.c.Cookie(refreshCookieName)
	if err != nil || cookie == "" {
		return nil, domain.ErrInvalidRefreshToken
	}
	sess, err := s.deps.Auth.Refresh(ctx, cookie)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidRefreshToken) {
			setRefreshCookie(call.c, "", -1)
		}
		return nil, err
	}
	setRefreshCookie(call.c, sess.RefreshToken, int(time.Until(sess.RefreshExpiresAt).Seconds()))
	return loginOutput{AccessToken: sess.AccessToken}, nil
}

func (s *Server) actionLogout(ctx context.Context, call actionCall[noInput]) (any, error) {
	if token, err := call.c.Cookie(refreshCookieName); err == nil && token != "" {
		if err := s.deps.Auth.Logout(ctx, token); err != nil {
			return nil, err
		}
	}
	setRefreshCookie(call.c, "", -1)
	return ok("logged out"), nil
}

func (s *Server) actionForgotPassword(ctx context.Context, call actionCall[emailInput]) (any, error) {
	email := call.In.Email
	if email == "" {
		return nil, domain.Invalid("email is required")
	}
	// In the background so the response time does not reveal whether the address exists.
	detached(ctx, actionForgotLimit, "forgot-password", func(ctx context.Context) error {
		return s.deps.Auth.ForgotPassword(ctx, email)
	})
	return ok("If that email is registered, a reset link has been sent"), nil
}

func (s *Server) actionResetPassword(ctx context.Context, call actionCall[resetInput]) (any, error) {
	if call.In.Token == "" || call.In.Password == "" {
		return nil, domain.Invalid("token and password are required")
	}
	if err := s.deps.Auth.ResetPassword(ctx, call.In.Token, call.In.Password); err != nil {
		return nil, err
	}
	return ok("password updated"), nil
}

// ---- photos ----

type imageOutput struct {
	ID         int    `json:"id"`
	RecipeID   int    `json:"recipe_id"`
	ImageURL   string `json:"image_url"`
	IsFeatured bool   `json:"is_featured"`
}

// actionUploadImage takes the photo as base64 text: GraphQL carries JSON, not files. The
// decoder streams, so the image is never held in memory twice; the recipe service checks the
// real content (JPEG/PNG/WebP), the size limit and who owns the recipe.
func (s *Server) actionUploadImage(ctx context.Context, call actionCall[uploadInput]) (any, error) {
	in := call.In
	if in.ContentBase64 == "" {
		return nil, domain.InvalidImage("no image data")
	}
	content := base64.NewDecoder(base64.StdEncoding, strings.NewReader(in.ContentBase64))
	img, err := s.deps.Recipes.AddImage(ctx, call.UserID, in.RecipeID, recipe.Upload{
		Content: content,
		Size:    int64(base64.StdEncoding.DecodedLen(len(in.ContentBase64))),
	})
	if err != nil {
		var corrupt base64.CorruptInputError
		if errors.As(err, &corrupt) {
			return nil, domain.InvalidImage("the image data is not valid base64")
		}
		return nil, err
	}
	return imageOutput{ID: img.ID, RecipeID: img.RecipeID, ImageURL: img.URL, IsFeatured: img.IsFeatured}, nil
}

func (s *Server) actionDeleteImage(ctx context.Context, call actionCall[deleteImageInput]) (any, error) {
	if err := s.deps.Recipes.DeleteImage(ctx, call.UserID, call.In.RecipeID, call.In.ImageID); err != nil {
		return nil, err
	}
	return ok("image deleted"), nil
}

func (s *Server) actionDeleteRecipe(ctx context.Context, call actionCall[deleteRecipeInput]) (any, error) {
	if err := s.deps.Recipes.DeleteRecipe(ctx, call.UserID, call.In.RecipeID); err != nil {
		return nil, err
	}
	return ok("recipe deleted"), nil
}

// ---- payments ----

type paymentOutput struct {
	CheckoutURL string `json:"checkout_url"`
	TxRef       string `json:"tx_ref"`
}

func (s *Server) actionInitiatePayment(ctx context.Context, call actionCall[initiatePaymentInput]) (any, error) {
	started, err := s.deps.Payments.StartPurchase(ctx, call.UserID, call.In.RecipeID)
	if err != nil {
		return nil, err
	}
	return paymentOutput{CheckoutURL: started.CheckoutURL, TxRef: started.TxRef}, nil
}

type verifyOutput struct {
	Status domain.PurchaseStatus `json:"status"`
}

func (s *Server) actionVerifyPayment(ctx context.Context, call actionCall[verifyPaymentInput]) (any, error) {
	status, err := s.deps.Payments.VerifyForUser(ctx, call.UserID, call.In.TxRef)
	if err != nil {
		return nil, err
	}
	return verifyOutput{Status: status}, nil
}
