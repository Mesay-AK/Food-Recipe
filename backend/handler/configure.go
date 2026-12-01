package handler

import "food-recipe/config"

var cfg *config.Config

// Configure must be called once at startup, before any other function in this package.
func Configure(c *config.Config) {
	cfg = c
	secretKey = []byte(c.JWTSecret)
	refreshSecretKey = []byte(c.JWTRefreshSecret)
}
