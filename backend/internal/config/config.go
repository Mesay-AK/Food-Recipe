// Package config loads and validates all runtime configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"

	"github.com/joho/godotenv"
)

const minSecretLen = 32

type Config struct {
	Port string

	// IPs/CIDRs of reverse proxies whose X-Forwarded-For header may be trusted. Empty
	// (the default) means client IPs always come from the TCP connection.
	TrustedProxies []string

	JWTSecret        string
	JWTRefreshSecret string

	HasuraEndpoint      string
	HasuraAdminSecret   string
	HasuraWebhookSecret string // shared secret Hasura event triggers send in X-Webhook-Secret

	SMTPHost      string
	SMTPPort      string
	EmailAddress  string
	EmailPassword string

	ChapaSecretKey     string
	ChapaWebhookSecret string
	ChapaCallbackURL   string // optional
	ChapaReturnURL     string

	FrontendURL string // base URL used in emailed links

	// Cloudinary stores recipe images (https://cloudinary.com/console shows all three).
	CloudinaryCloudName string
	CloudinaryAPIKey    string
	CloudinaryAPISecret string
}

// Load reads configuration from the environment (loading a .env file first if one
// exists) and returns an error listing everything that is missing or invalid.
func Load() (*Config, error) {
	_ = godotenv.Load() // a missing .env is fine: real env vars take precedence
	return loadFrom(os.Getenv)
}

func loadFrom(get func(string) string) (*Config, error) {
	c := &Config{
		Port:                orDefault(get("BACKEND_PORT"), "8081"),
		TrustedProxies:      splitList(get("TRUSTED_PROXIES")),
		JWTSecret:           get("JWT_SECRET"),
		JWTRefreshSecret:    get("JWT_REFRESH_SECRET"),
		HasuraEndpoint:      get("HASURA_GRAPHQL_ENDPOINT"),
		HasuraAdminSecret:   get("HASURA_GRAPHQL_ADMIN_SECRET"),
		HasuraWebhookSecret: get("WEBHOOK_SECRET"),
		SMTPHost:            orDefault(get("SMTP_HOST"), "smtp.gmail.com"),
		SMTPPort:            orDefault(get("SMTP_PORT"), "587"),
		EmailAddress:        get("EMAIL_ADDRESS"),
		EmailPassword:       get("EMAIL_SENDER_PASSWORD"),
		ChapaSecretKey:      get("CHAPA_SECRET_KEY"),
		ChapaWebhookSecret:  get("CHAPA_WEBHOOK_SECRET"),
		ChapaCallbackURL:    get("CHAPA_CALLBACK_URL"),
		ChapaReturnURL:      get("CHAPA_RETURN_URL"),
		FrontendURL:         strings.TrimRight(get("FRONTEND_URL"), "/"),
		CloudinaryCloudName: get("CLOUDINARY_CLOUD_NAME"),
		CloudinaryAPIKey:    get("CLOUDINARY_API_KEY"),
		CloudinaryAPISecret: get("CLOUDINARY_API_SECRET"),
	}

	var problems []string
	required := map[string]string{
		"HASURA_GRAPHQL_ENDPOINT":     c.HasuraEndpoint,
		"HASURA_GRAPHQL_ADMIN_SECRET": c.HasuraAdminSecret,
		"EMAIL_ADDRESS":               c.EmailAddress,
		"EMAIL_SENDER_PASSWORD":       c.EmailPassword,
		"CHAPA_SECRET_KEY":            c.ChapaSecretKey,
		"CHAPA_WEBHOOK_SECRET":        c.ChapaWebhookSecret,
		"CHAPA_RETURN_URL":            c.ChapaReturnURL,
		"FRONTEND_URL":                c.FrontendURL,
		"CLOUDINARY_CLOUD_NAME":       c.CloudinaryCloudName,
		"CLOUDINARY_API_KEY":          c.CloudinaryAPIKey,
		"CLOUDINARY_API_SECRET":       c.CloudinaryAPISecret,
	}
	for name, v := range required {
		if v == "" {
			problems = append(problems, name+" is required")
		}
	}

	for name, v := range map[string]string{
		"JWT_SECRET":         c.JWTSecret,
		"JWT_REFRESH_SECRET": c.JWTRefreshSecret,
		"WEBHOOK_SECRET":     c.HasuraWebhookSecret,
		// Hasura's admin secret is full access to the database API.
		"HASURA_GRAPHQL_ADMIN_SECRET": c.HasuraAdminSecret,
	} {
		if len(v) < minSecretLen {
			problems = append(problems, fmt.Sprintf("%s is required and must be at least %d characters", name, minSecretLen))
		}
	}
	// Each secret protects something different; sharing one turns a leak of any into a leak of all.
	secrets := []struct{ name, value string }{
		{"JWT_SECRET", c.JWTSecret}, {"JWT_REFRESH_SECRET", c.JWTRefreshSecret},
		{"WEBHOOK_SECRET", c.HasuraWebhookSecret}, {"HASURA_GRAPHQL_ADMIN_SECRET", c.HasuraAdminSecret},
	}
	for i, a := range secrets {
		for _, b := range secrets[i+1:] {
			if a.value != "" && a.value == b.value {
				problems = append(problems, a.name+" and "+b.name+" must differ")
			}
		}
	}

	for name, v := range map[string]string{
		"HASURA_GRAPHQL_ENDPOINT": c.HasuraEndpoint,
		"CHAPA_RETURN_URL":        c.ChapaReturnURL,
		"CHAPA_CALLBACK_URL":      c.ChapaCallbackURL,
		"FRONTEND_URL":            c.FrontendURL,
	} {
		if v == "" {
			continue
		}
		u, err := url.Parse(v)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			problems = append(problems, name+" must be an absolute http(s) URL")
			continue
		}
		// Links in emails, payment redirects and the Secure refresh cookie need https; plain http is
		// for running on your own machine only. (Hasura is reached over the private network.)
		if name != "HASURA_GRAPHQL_ENDPOINT" && u.Scheme != "https" && !isLoopback(u.Hostname()) {
			problems = append(problems, name+" must use https (http is only accepted for localhost)")
		}
	}

	if len(problems) > 0 {
		sort.Strings(problems) // map iteration order is random
		return nil, errors.New("invalid configuration:\n  - " + strings.Join(problems, "\n  - "))
	}
	return c, nil
}

func isLoopback(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

func orDefault(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

func splitList(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
