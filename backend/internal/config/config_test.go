package config

import (
	"strings"
	"testing"
)

func validEnv() map[string]string {
	return map[string]string{
		"JWT_SECRET":                  strings.Repeat("a", 32),
		"JWT_REFRESH_SECRET":          strings.Repeat("b", 32),
		"HASURA_GRAPHQL_ENDPOINT":     "http://hasura:8080/v1/graphql",
		"HASURA_GRAPHQL_ADMIN_SECRET": "admin",
		"WEBHOOK_SECRET":              strings.Repeat("c", 32),
		"EMAIL_ADDRESS":               "a@b.co",
		"EMAIL_SENDER_PASSWORD":       "pw",
		"CHAPA_SECRET_KEY":            "k",
		"CHAPA_WEBHOOK_SECRET":        "s",
		"CHAPA_RETURN_URL":            "https://x.test/done",
		"FRONTEND_URL":                "https://x.test/",
		"CLOUDINARY_CLOUD_NAME":       "demo",
		"CLOUDINARY_API_KEY":          "key",
		"CLOUDINARY_API_SECRET":       "secret",
	}
}

func load(env map[string]string) (*Config, error) {
	return loadFrom(func(k string) string { return env[k] })
}

func TestLoadValid(t *testing.T) {
	c, err := load(validEnv())
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "8081" || c.FrontendURL != "https://x.test" {
		t.Fatalf("defaults/normalisation wrong: %+v", c)
	}
}

func TestLoadRejectsBadConfig(t *testing.T) {
	cases := map[string]func(map[string]string){
		"missing secret":   func(e map[string]string) { delete(e, "JWT_SECRET") },
		"short secret":     func(e map[string]string) { e["JWT_SECRET"] = "short" },
		"same secrets":     func(e map[string]string) { e["JWT_REFRESH_SECRET"] = e["JWT_SECRET"] },
		"missing hasura":   func(e map[string]string) { delete(e, "HASURA_GRAPHQL_ENDPOINT") },
		"bad url":          func(e map[string]string) { e["FRONTEND_URL"] = "not a url" },
		"wildcard cors":    func(e map[string]string) { e["CORS_ALLOWED_ORIGINS"] = "*" },
		"cors with path":   func(e map[string]string) { e["CORS_ALLOWED_ORIGINS"] = "https://a.com/x" },
		"missing chapa wh": func(e map[string]string) { delete(e, "CHAPA_WEBHOOK_SECRET") },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			env := validEnv()
			mutate(env)
			if _, err := load(env); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestLoadParsesLists(t *testing.T) {
	env := validEnv()
	env["CORS_ALLOWED_ORIGINS"] = "https://a.example.com, https://b.example.com ,"
	env["TRUSTED_PROXIES"] = "10.0.0.0/8"
	c, err := load(env)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.CORSAllowedOrigins) != 2 || c.CORSAllowedOrigins[1] != "https://b.example.com" || len(c.TrustedProxies) != 1 {
		t.Fatalf("%+v", c)
	}
}
