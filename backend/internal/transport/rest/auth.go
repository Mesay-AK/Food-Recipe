package rest

import (
	"context"
	"errors"
	"net/http"
	"time"

	"food-recipe/internal/domain"
	"food-recipe/internal/service/auth"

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
	if !bindJSON(c, &req) {
		fail(c, http.StatusBadRequest, "name, email and password are required")
		return
	}
	err := s.deps.Auth.Register(c.Request.Context(), auth.RegisterInput{Name: req.Name, Email: req.Email, Password: req.Password})
	switch {
	case err == nil:
		c.JSON(http.StatusCreated, gin.H{"message": "registration complete"})
	case errors.Is(err, domain.ErrInvalidInput):
		fail(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrEmailTaken):
		fail(c, http.StatusConflict, err.Error())
	default:
		serverError(c, http.StatusInternalServerError, "Registration failed", "register failed", err)
	}
}

func (s *Server) login(c *gin.Context) {
	var req loginRequest
	if !bindJSON(c, &req) {
		fail(c, http.StatusBadRequest, "Invalid input")
		return
	}
	sess, err := s.deps.Auth.Login(c.Request.Context(), req.Email, req.Password)
	switch {
	case err == nil:
		startSession(c, sess)
	case errors.Is(err, domain.ErrInvalidCredentials):
		fail(c, http.StatusUnauthorized, err.Error())
	default:
		serverError(c, http.StatusInternalServerError, "Login failed", "login failed", err)
	}
}

// refresh rotates the refresh token: the cookie is replaced on every call.
func (s *Server) refresh(c *gin.Context) {
	cookie, err := c.Cookie(refreshCookieName)
	if err != nil || cookie == "" {
		fail(c, http.StatusUnauthorized, "No refresh token provided")
		return
	}
	sess, err := s.deps.Auth.Refresh(c.Request.Context(), cookie)
	switch {
	case err == nil:
		startSession(c, sess)
	case errors.Is(err, domain.ErrInvalidRefreshToken):
		setRefreshCookie(c, "", -1)
		fail(c, http.StatusUnauthorized, "Invalid refresh token")
	default:
		serverError(c, http.StatusInternalServerError, "Could not refresh session", "refresh failed", err)
	}
}

func (s *Server) logout(c *gin.Context) {
	if refreshToken, err := c.Cookie(refreshCookieName); err == nil && refreshToken != "" {
		if err := s.deps.Auth.Logout(c.Request.Context(), refreshToken); err != nil {
			serverError(c, http.StatusInternalServerError, "Failed to log out", "logout failed", err)
			return
		}
	}
	// Logging out without a session is not an error.
	setRefreshCookie(c, "", -1)
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

func (s *Server) forgotPassword(c *gin.Context) {
	var req forgotPasswordRequest
	if !bindJSON(c, &req) {
		fail(c, http.StatusBadRequest, "Invalid request body")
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
	if !bindJSON(c, &req) {
		fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	err := s.deps.Auth.ResetPassword(c.Request.Context(), req.Token, req.Password)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{"message": "Password reset successfully"})
	case errors.Is(err, domain.ErrInvalidInput):
		fail(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrInvalidResetToken):
		fail(c, http.StatusBadRequest, "Invalid or expired reset token")
	default:
		serverError(c, http.StatusInternalServerError, "Error while resetting password", "reset password failed", err)
	}
}
