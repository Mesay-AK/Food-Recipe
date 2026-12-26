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
		"HASURA_GRAPHQL_ADMIN_SECRET": strings.Repeat("d", 32),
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
		"short admin":      func(e map[string]string) { e["HASURA_GRAPHQL_ADMIN_SECRET"] = "admin" },
		"admin = jwt":      func(e map[string]string) { e["HASURA_GRAPHQL_ADMIN_SECRET"] = e["JWT_SECRET"] },
		"webhook = jwt":    func(e map[string]string) { e["WEBHOOK_SECRET"] = e["JWT_SECRET"] },
		"http frontend":    func(e map[string]string) { e["FRONTEND_URL"] = "http://shop.example.com" },
		"http return url":  func(e map[string]string) { e["CHAPA_RETURN_URL"] = "http://shop.example.com/done" },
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
	env["TRUSTED_PROXIES"] = "10.0.0.0/8"
	c, err := load(env)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.TrustedProxies) != 1 {
		t.Fatalf("%+v", c)
	}
}

func TestPlainHTTPIsAcceptedOnlyForLocalhost(t *testing.T) {
	env := validEnv()
	env["FRONTEND_URL"] = "http://localhost:3000"
	env["CHAPA_RETURN_URL"] = "http://127.0.0.1:3000/payment/return"
	if _, err := load(env); err != nil {
		t.Fatalf("local development must keep working: %v", err)
	}
}
