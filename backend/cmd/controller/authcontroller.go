package controller

import (
	"errors"
	"food-recipe/authentication"
	"food-recipe/database"
	"food-recipe/handler"
	"food-recipe/models"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterUser(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name (3-50 chars), a valid email and a password (8-72 chars) are required"})
		return
	}

	err := authentication.RegisterUser(req.Name, req.Email, req.Password)
	switch {
	case err == nil:
		c.JSON(http.StatusCreated, gin.H{"message": "registration complete"})
	case errors.Is(err, authentication.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, authentication.ErrEmailTaken):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		log.Printf("register: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Registration failed"})
	}
}

const refreshCookieName = "refresh_token"

// setRefreshCookie / clearRefreshCookie use identical attributes so the browser
// treats them as the same cookie.
func setRefreshCookie(c *gin.Context, token string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(refreshCookieName, token, maxAge, "/", "", true, true)
}

func LoginUser(c *gin.Context) {
	var logInReq models.LoginDetails
	if err := c.ShouldBindJSON(&logInReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	accessToken, refreshToken, err := authentication.LoginUser(logInReq.Email, logInReq.Password)
	switch {
	case errors.Is(err, authentication.ErrInvalidCredentials):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	case err != nil:
		log.Printf("login: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Login failed"})
		return
	}

	setRefreshCookie(c, refreshToken, int(handler.RefreshTokenTTL.Seconds()))
	c.JSON(http.StatusOK, gin.H{"access_token": accessToken})
}

// RefreshToken rotates the refresh token: the cookie is replaced on every call.
func RefreshToken(c *gin.Context) {
	cookie, err := c.Cookie(refreshCookieName)
	if err != nil || cookie == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No refresh token provided"})
		return
	}

	accessToken, newRefresh, err := authentication.RefreshSession(cookie)
	switch {
	case errors.Is(err, database.ErrInvalidRefreshToken):
		setRefreshCookie(c, "", -1)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
		return
	case err != nil:
		log.Printf("refresh: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not refresh session"})
		return
	}

	setRefreshCookie(c, newRefresh, int(handler.RefreshTokenTTL.Seconds()))
	c.JSON(http.StatusOK, gin.H{"access_token": accessToken})
}

func ForgotPassword(c *gin.Context) {
	var email models.Email
	if err := c.ShouldBindJSON(&email); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Run in the background so response time doesn't reveal whether the address is
	// registered. The response is identical either way.
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("forgot password panic: %v", r)
			}
		}()
		if err := authentication.ForgotPassword(email); err != nil {
			log.Printf("forgot password: %v", err)
		}
	}()

	c.JSON(http.StatusOK, gin.H{"message": "If that email is registered, a reset link has been sent"})
}

func ResetPassword(c *gin.Context) {
	var requestData models.ResetrequestData
	if err := c.ShouldBindJSON(&requestData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := authentication.ResetPassword(requestData); err != nil {
		if errors.Is(err, database.ErrInvalidResetToken) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expired reset token"})
			return
		}
		log.Printf("reset password: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error while resetting password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password reset successfully"})
}

func Logout(c *gin.Context) {
	if refreshToken, err := c.Cookie(refreshCookieName); err == nil && refreshToken != "" {
		if err := authentication.Logout(refreshToken); err != nil {
			log.Printf("logout: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to log out"})
			return
		}
	}
	// Logging out without a session is not an error.
	setRefreshCookie(c, "", -1)
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}
