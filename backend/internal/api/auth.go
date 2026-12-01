package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"food-recipe/internal/auth"
	"food-recipe/internal/database"
	"food-recipe/internal/models"
	"food-recipe/internal/token"

	"github.com/gin-gonic/gin"
)

const refreshCookieName = "refresh_token"

// setRefreshCookie / clearing use identical attributes so the browser treats them as
// the same cookie.
func setRefreshCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(refreshCookieName, value, maxAge, "/", "", true, true)
}

func (s *Server) register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name (3-50 chars), a valid email and a password (8-72 chars) are required"})
		return
	}

	err := s.deps.Auth.Register(c.Request.Context(), req.Name, req.Email, req.Password)
	switch {
	case err == nil:
		c.JSON(http.StatusCreated, gin.H{"message": "registration complete"})
	case errors.Is(err, auth.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, auth.ErrEmailTaken):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		slog.ErrorContext(c.Request.Context(), "register failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Registration failed"})
	}
}

func (s *Server) login(c *gin.Context) {
	var req models.LoginDetails
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	accessToken, refreshToken, err := s.deps.Auth.Login(c.Request.Context(), req.Email, req.Password)
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	case err != nil:
		slog.ErrorContext(c.Request.Context(), "login failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Login failed"})
		return
	}

	setRefreshCookie(c, refreshToken, int(token.RefreshTTL.Seconds()))
	c.JSON(http.StatusOK, gin.H{"access_token": accessToken})
}

// refreshToken rotates the refresh token: the cookie is replaced on every call.
func (s *Server) refreshToken(c *gin.Context) {
	cookie, err := c.Cookie(refreshCookieName)
	if err != nil || cookie == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No refresh token provided"})
		return
	}

	accessToken, newRefresh, err := s.deps.Auth.Refresh(c.Request.Context(), cookie)
	switch {
	case errors.Is(err, database.ErrInvalidRefreshToken):
		setRefreshCookie(c, "", -1)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
		return
	case err != nil:
		slog.ErrorContext(c.Request.Context(), "refresh failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not refresh session"})
		return
	}

	setRefreshCookie(c, newRefresh, int(token.RefreshTTL.Seconds()))
	c.JSON(http.StatusOK, gin.H{"access_token": accessToken})
}

func (s *Server) forgotPassword(c *gin.Context) {
	var req models.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Run in the background so response time doesn't reveal whether the address is
	// registered. The response is identical either way. The request context is detached
	// because it is cancelled as soon as we respond.
	bg := context.WithoutCancel(c.Request.Context())
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("forgot password panic", "panic", r)
			}
		}()
		ctx, cancel := context.WithTimeout(bg, 45*time.Second)
		defer cancel()
		if err := s.deps.Auth.ForgotPassword(ctx, req.Email); err != nil {
			slog.Error("forgot password failed", "error", err)
		}
	}()

	c.JSON(http.StatusOK, gin.H{"message": "If that email is registered, a reset link has been sent"})
}

func (s *Server) resetPassword(c *gin.Context) {
	var req models.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := s.deps.Auth.ResetPassword(c.Request.Context(), req.Token, req.Password); err != nil {
		if errors.Is(err, database.ErrInvalidResetToken) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expired reset token"})
			return
		}
		slog.ErrorContext(c.Request.Context(), "reset password failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error while resetting password"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Password reset successfully"})
}

func (s *Server) logout(c *gin.Context) {
	if refreshToken, err := c.Cookie(refreshCookieName); err == nil && refreshToken != "" {
		if err := s.deps.Auth.Logout(c.Request.Context(), refreshToken); err != nil {
			slog.ErrorContext(c.Request.Context(), "logout failed", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to log out"})
			return
		}
	}
	// Logging out without a session is not an error.
	setRefreshCookie(c, "", -1)
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}
