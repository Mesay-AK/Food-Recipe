package token

import (
	"strings"
	"testing"
	"time"

	"food-recipe/internal/models"

	"github.com/golang-jwt/jwt/v5"
)

func newManager(t *testing.T) *Manager {
	t.Helper()
	m, err := NewManager(strings.Repeat("a", 32), strings.Repeat("b", 32))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

var subject = Subject{ID: "u1", Name: "Abebe", Email: "a@b.co", Role: "user"}

func TestRoundTrip(t *testing.T) {
	m := newManager(t)
	tok, err := m.NewAccess(subject)
	if err != nil {
		t.Fatal(err)
	}
	c, err := m.ParseAccess(tok)
	if err != nil || c.HasuraClaims.UserID != "u1" || c.HasuraClaims.Role != "user" || len(c.HasuraClaims.Roles) != 1 {
		t.Fatalf("claims=%+v err=%v", c, err)
	}

	admin, _ := m.NewAccess(Subject{ID: "a1", Role: "admin"})
	if c, _ := m.ParseAccess(admin); len(c.HasuraClaims.Roles) != 2 {
		t.Fatalf("admin roles: %+v", c.HasuraClaims.Roles)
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
	sign := func(method jwt.SigningMethod, key interface{}, c models.Claims) string {
		s, err := jwt.NewWithClaims(method, c).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	valid := func() models.Claims {
		return models.Claims{
			HasuraClaims: models.HasuraClaims{UserID: "u1"},
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer: issuer, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		}
	}
	key := []byte(strings.Repeat("a", 32))

	expired := valid()
	expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	noExp := valid()
	noExp.ExpiresAt = nil
	wrongIss := valid()
	wrongIss.Issuer = "someone-else"
	noUser := valid()
	noUser.HasuraClaims.UserID = ""

	cases := map[string]string{
		"valid control (must pass)": sign(jwt.SigningMethodHS256, key, valid()),
		"expired":                   sign(jwt.SigningMethodHS256, key, expired),
		"no expiry":                 sign(jwt.SigningMethodHS256, key, noExp),
		"wrong issuer":              sign(jwt.SigningMethodHS256, key, wrongIss),
		"no user id":                sign(jwt.SigningMethodHS256, key, noUser),
		"wrong key":                 sign(jwt.SigningMethodHS256, []byte(strings.Repeat("z", 32)), valid()),
		"alg none":                  sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid()),
		"hs512":                     sign(jwt.SigningMethodHS512, key, valid()),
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

func TestHashAndRandom(t *testing.T) {
	if Hash("abc") == "abc" || Hash("abc") != Hash("abc") || Hash("abc") == Hash("abd") {
		t.Fatal("Hash misbehaves")
	}
	a, _ := RandomHex(16)
	b, _ := RandomHex(16)
	if len(a) != 32 || a == b {
		t.Fatal("RandomHex misbehaves")
	}
	r1, _ := NewResetToken()
	r2, _ := NewResetToken()
	if len(r1) < 40 || r1 == r2 {
		t.Fatal("NewResetToken misbehaves")
	}
}
