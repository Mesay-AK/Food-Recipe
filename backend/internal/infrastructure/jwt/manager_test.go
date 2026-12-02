package jwt

import (
	"strings"
	"testing"
	"time"

	"food-recipe/internal/domain"

	gojwt "github.com/golang-jwt/jwt/v5"
)

func newManager(t *testing.T) *Manager {
	t.Helper()
	m, err := NewManager(strings.Repeat("a", 32), strings.Repeat("b", 32))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

var subject = domain.User{ID: "u1", Name: "Abebe", Email: "a@b.co", Role: "user"}

func TestRoundTrip(t *testing.T) {
	m := newManager(t)
	tok, err := m.NewAccess(subject)
	if err != nil {
		t.Fatal(err)
	}
	p, err := m.ParseAccess(tok)
	if err != nil || p.UserID != "u1" || p.Role != "user" {
		t.Fatalf("principal=%+v err=%v", p, err)
	}
	// Hasura REQUIRES default-role and allowed-roles; without them it rejects the token.
	raw := &claims{}
	if _, _, err := gojwt.NewParser().ParseUnverified(tok, raw); err != nil || len(raw.HasuraClaims.Roles) != 1 || raw.HasuraClaims.DefaultRole != "user" {
		t.Fatalf("roles: %+v %v", raw.HasuraClaims, err)
	}

	admin, _ := m.NewAccess(domain.User{ID: "a1", Role: "admin"})
	raw = &claims{}
	gojwt.NewParser().ParseUnverified(admin, raw)
	if raw.HasuraClaims.DefaultRole != "user" || raw.HasuraClaims.AccountRole != "admin" || len(raw.HasuraClaims.Roles) != 2 {
		t.Fatalf("admin roles: %+v", raw.HasuraClaims.Roles)
	}
}

func TestTokensAreUnique(t *testing.T) {
	m := newManager(t)
	a, _ := m.NewRefresh(subject)
	b, _ := m.NewRefresh(subject)
	if a == b {
		t.Fatal("identical refresh tokens issued in the same second")
	}
}

func TestAccessAndRefreshAreNotInterchangeable(t *testing.T) {
	m := newManager(t)
	access, _ := m.NewAccess(subject)
	refresh, _ := m.NewRefresh(subject)
	if _, err := m.ParseRefresh(access); err == nil {
		t.Fatal("access token accepted as refresh token")
	}
	if _, err := m.ParseAccess(refresh); err == nil {
		t.Fatal("refresh token accepted as access token")
	}
}

func TestRejectsBadTokens(t *testing.T) {
	m := newManager(t)
	sign := func(method gojwt.SigningMethod, key interface{}, c claims) string {
		s, err := gojwt.NewWithClaims(method, c).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	valid := func() claims {
		return claims{
			HasuraClaims: hasuraClaims{UserID: "u1"},
			RegisteredClaims: gojwt.RegisteredClaims{
				Issuer: issuer, ExpiresAt: gojwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		}
	}
	key := []byte(strings.Repeat("a", 32))

	expired := valid()
	expired.ExpiresAt = gojwt.NewNumericDate(time.Now().Add(-time.Minute))
	noExp := valid()
	noExp.ExpiresAt = nil
	wrongIss := valid()
	wrongIss.Issuer = "someone-else"
	noUser := valid()
	noUser.HasuraClaims.UserID = ""

	cases := map[string]string{
		"valid control (must pass)": sign(gojwt.SigningMethodHS256, key, valid()),
		"expired":                   sign(gojwt.SigningMethodHS256, key, expired),
		"no expiry":                 sign(gojwt.SigningMethodHS256, key, noExp),
		"wrong issuer":              sign(gojwt.SigningMethodHS256, key, wrongIss),
		"no user id":                sign(gojwt.SigningMethodHS256, key, noUser),
		"wrong key":                 sign(gojwt.SigningMethodHS256, []byte(strings.Repeat("z", 32)), valid()),
		"alg none":                  sign(gojwt.SigningMethodNone, gojwt.UnsafeAllowNoneSignatureType, valid()),
		"hs512":                     sign(gojwt.SigningMethodHS512, key, valid()),
		"garbage":                   "not.a.token",
		"empty":                     "",
	}
	for name, tok := range cases {
		_, err := m.ParseAccess(tok)
		if strings.HasPrefix(name, "valid control") {
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestNewManagerRequiresSecrets(t *testing.T) {
	if _, err := NewManager("", "x"); err == nil {
		t.Fatal("empty access secret accepted")
	}
	if _, err := NewManager("x", ""); err == nil {
		t.Fatal("empty refresh secret accepted")
	}
}
