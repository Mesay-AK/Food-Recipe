package rest

import (
	"context"
	"errors"
	"net/http"
	"time"

	"food-recipe/internal/domain"
	"food-recipe/internal/service/auth"
	"food-recipe/internal/transport/rest/apierror"

	"github.com/gin-gonic/gin"
)

const refreshCookieName = "refresh_token"

// setRefreshCookie / clearing use identical attributes so the browser treats them as
// the same cookie.
func setRefreshCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(refreshCookieName, value, maxAge, "/", "", true, true)
}

func startSession(c *gin.Context, s auth.Session) {
	setRefreshCookie(c, s.RefreshToken, int(time.Until(s.RefreshExpiresAt).Seconds()))
	c.JSON(http.StatusOK, gin.H{"access_token": s.AccessToken})
}

// Request DTOs only check that fields are present; the rules (lengths, formats) are
// enforced once, in the service.

type registerRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type forgotPasswordRequest struct {
	Email string `json:"email" binding:"required"`
}

type resetPasswordRequest struct {
	Token    string `json:"token" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (s *Server) register(c *gin.Context) {
	var req registerRequest
	if err := bindJSON(c, &req); err != nil {
		badRequest(c, err, "name, email and password are required")
		return
	}
	err := s.deps.Auth.Register(c.Request.Context(), auth.RegisterInput{Name: req.Name, Email: req.Email, Password: req.Password})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "registration complete"})
}

func (s *Server) login(c *gin.Context) {
	var req loginRequest
	if err := bindJSON(c, &req); err != nil {
		badRequest(c, err, "email and password are required")
		return
	}
	sess, err := s.deps.Auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		respondError(c, err)
		return
	}
	startSession(c, sess)
}

// refresh rotates the refresh token: the cookie is replaced on every call.
func (s *Server) refresh(c *gin.Context) {
	cookie, err := c.Cookie(refreshCookieName)
	if err != nil || cookie == "" {
		apierror.Write(c, http.StatusUnauthorized, apierror.InvalidRefreshToken, "No refresh token provided")
		return
	}
	sess, err := s.deps.Auth.Refresh(c.Request.Context(), cookie)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidRefreshToken) {
			setRefreshCookie(c, "", -1) // a rejected token is dead; don't let the browser resend it
		}
		respondError(c, err)
		return
	}
	startSession(c, sess)
}

func (s *Server) logout(c *gin.Context) {
	if refreshToken, err := c.Cookie(refreshCookieName); err == nil && refreshToken != "" {
		if err := s.deps.Auth.Logout(c.Request.Context(), refreshToken); err != nil {
			respondError(c, err)
			return
		}
	}
	// Logging out without a session is not an error.
	setRefreshCookie(c, "", -1)
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

func (s *Server) forgotPassword(c *gin.Context) {
	var req forgotPasswordRequest
	if err := bindJSON(c, &req); err != nil {
		badRequest(c, err, "email is required")
		return
	}
	// Done in the background so response time doesn't reveal whether the address is
	// registered. The response is identical either way.
	detached(c.Request.Context(), 45*time.Second, "forgot-password", func(ctx context.Context) error {
		return s.deps.Auth.ForgotPassword(ctx, req.Email)
	})
	c.JSON(http.StatusOK, gin.H{"message": "If that email is registered, a reset link has been sent"})
}

func (s *Server) resetPassword(c *gin.Context) {
	var req resetPasswordRequest
	if err := bindJSON(c, &req); err != nil {
		badRequest(c, err, "token and password are required")
		return
	}
	if err := s.deps.Auth.ResetPassword(c.Request.Context(), req.Token, req.Password); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Password reset successfully"})
}
