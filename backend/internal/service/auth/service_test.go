package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"food-recipe/internal/domain"
	"food-recipe/internal/infrastructure/jwt"
	"food-recipe/internal/pkg/secret"
	"food-recipe/internal/testutil"

	"golang.org/x/crypto/bcrypt"
)

func setup(t *testing.T) (*Service, *testutil.MemDB, *testutil.FakeMailer) {
	t.Helper()
	tm, err := jwt.NewManager(strings.Repeat("a", 32), strings.Repeat("b", 32))
	if err != nil {
		t.Fatal(err)
	}
	store, mailer := testutil.NewMemDB(), &testutil.FakeMailer{}
	svc, err := NewService(store, tm, mailer, WithBcryptCost(bcrypt.MinCost))
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Register(context.Background(), RegisterInput{Name: "Abebe", Email: "a@b.co", Password: "correct-horse"}); err != nil {
		t.Fatal(err)
	}
	return svc, store, mailer
}

var ctx = context.Background()

func mustLogin(t *testing.T, svc *Service) Session {
	t.Helper()
	sess, err := svc.Login(ctx, "a@b.co", "correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	return sess
}

// login returns a fresh refresh token for the seeded user.
func login(t *testing.T, svc *Service) string {
	t.Helper()
	return mustLogin(t, svc).RefreshToken
}

func TestRegister(t *testing.T) {
	svc, store, _ := setup(t)

	if err := svc.Register(ctx, RegisterInput{Name: "Other", Email: "A@B.CO ", Password: "correct-horse"}); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("duplicate (case/space-insensitive) not detected: %v", err)
	}
	for name, args := range map[string][3]string{
		"short name":     {"ab", "x@y.co", "correct-horse"},
		"bad email":      {"Abebe", "nope", "correct-horse"},
		"short password": {"Abebe", "x@y.co", "short"},
		"long password":  {"Abebe", "x@y.co", strings.Repeat("x", 73)},
	} {
		if err := svc.Register(ctx, RegisterInput{Name: args[0], Email: args[1], Password: args[2]}); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("%s: %v", name, err)
		}
	}

	// A lookup failure must not be mistaken for "email is free".
	store.Failures["GetUserByEmail"] = errors.New("hasura down")
	if err := svc.Register(ctx, RegisterInput{Name: "Newuser", Email: "new@b.co", Password: "correct-horse"}); err == nil || errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("outage should surface as an error: %v", err)
	}
	store.Failures = map[string]error{}
	if len(store.Users) != 1 {
		t.Fatal("no user should have been created by failed registrations")
	}

	// The password is stored hashed, and the role can't be chosen by the client.
	for _, u := range store.Users {
		if u.PasswordHash == "correct-horse" || u.Role != "user" {
			t.Fatalf("stored user: %+v", u)
		}
	}
}

func TestLogin(t *testing.T) {
	svc, store, _ := setup(t)

	sess, err := svc.Login(ctx, " A@B.co", "correct-horse")
	access, refresh := sess.AccessToken, sess.RefreshToken
	if err != nil || access == "" || refresh == "" || !sess.RefreshExpiresAt.After(time.Now().Add(24*time.Hour)) {
		t.Fatalf("login: %v", err)
	}
	if _, plaintext := store.Refresh[refresh]; plaintext || len(store.Refresh) != 1 {
		t.Fatal("refresh token must be stored hashed")
	}
	if _, ok := store.Refresh[secret.Hash(refresh)]; !ok {
		t.Fatal("hash of token not stored")
	}

	for name, args := range map[string][2]string{
		"wrong password": {"a@b.co", "wrong-password"},
		"unknown user":   {"nobody@b.co", "correct-horse"},
	} {
		if _, err := svc.Login(ctx, args[0], args[1]); !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Errorf("%s: %v", name, err)
		}
	}

	store.Failures["GetUserByEmail"] = errors.New("hasura down")
	if _, err := svc.Login(ctx, "a@b.co", "correct-horse"); err == nil || errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("outage must not look like bad credentials: %v", err)
	}
}

func TestRefreshRotatesAndDetectsReplay(t *testing.T) {
	svc, store, _ := setup(t)
	r1 := login(t, svc)
	other := login(t, svc) // second device
	if len(store.Refresh) != 2 {
		t.Fatalf("expected 2 concurrent sessions, have %d", len(store.Refresh))
	}

	rotated, err := svc.Refresh(ctx, r1)
	r2 := rotated.RefreshToken
	if err != nil || rotated.AccessToken == "" || r2 == "" || r2 == r1 {
		t.Fatalf("rotation failed: %v", err)
	}

	// Presenting the already-used token again is replay: rejected, and it revokes every
	// session, including the rotated one and the other device's.
	if _, err := svc.Refresh(ctx, r1); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("replay not rejected: %v", err)
	}
	if len(store.Refresh) != 0 {
		t.Fatalf("sessions should be revoked after replay, have %d", len(store.Refresh))
	}
	for name, tok := range map[string]string{"rotated": r2, "other device": other} {
		if _, err := svc.Refresh(ctx, tok); !errors.Is(err, domain.ErrInvalidRefreshToken) {
			t.Errorf("%s token must be revoked after replay: %v", name, err)
		}
	}
}

func TestRefreshRejectsAccessTokenAndGarbage(t *testing.T) {
	svc, _, _ := setup(t)
	access := mustLogin(t, svc).AccessToken
	for _, tok := range []string{access, "garbage", ""} {
		if _, err := svc.Refresh(ctx, tok); !errors.Is(err, domain.ErrInvalidRefreshToken) {
			t.Errorf("%q accepted: %v", tok, err)
		}
	}
}

func TestRefreshForDeletedUser(t *testing.T) {
	svc, store, _ := setup(t)
	r := login(t, svc)
	store.Users = map[string]domain.User{}
	if _, err := svc.Refresh(ctx, r); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("deleted user kept their session: %v", err)
	}
}

func TestLogoutInvalidatesRefreshToken(t *testing.T) {
	svc, _, _ := setup(t)
	r := login(t, svc)
	if err := svc.Logout(ctx, r); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Refresh(ctx, r); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("token still valid after logout: %v", err)
	}
}

func TestPasswordResetFlow(t *testing.T) {
	svc, store, mailer := setup(t)
	session := login(t, svc)

	// Unknown addresses look identical to the caller and send nothing.
	if err := svc.ForgotPassword(ctx, "nobody@b.co"); err != nil || len(mailer.Resets()) != 0 {
		t.Fatalf("unknown email: err=%v sent=%d", err, len(mailer.Resets()))
	}

	if err := svc.ForgotPassword(ctx, "A@b.co"); err != nil || len(mailer.Resets()) != 1 {
		t.Fatalf("forgot: %v sent=%d", err, len(mailer.Resets()))
	}
	raw := mailer.Resets()[0].Token
	if _, plaintext := store.Resets[raw]; plaintext {
		t.Fatal("reset token must be stored hashed")
	}

	if err := svc.ResetPassword(ctx, raw, "brand-new-password"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Login(ctx, "a@b.co", "correct-horse"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatal("old password still works")
	}
	if _, err := svc.Login(ctx, "a@b.co", "brand-new-password"); err != nil {
		t.Fatalf("new password rejected: %v", err)
	}
	if _, err := svc.Refresh(ctx, session); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatal("existing sessions must be revoked by a password reset")
	}

	// Single use.
	if err := svc.ResetPassword(ctx, raw, "another-password"); !errors.Is(err, domain.ErrInvalidResetToken) {
		t.Fatalf("reset token reusable: %v", err)
	}
}

func TestResetRejectsExpiredAndUnknownTokens(t *testing.T) {
	svc, store, mailer := setup(t)
	if err := svc.ResetPassword(ctx, "never-issued", "brand-new-password"); !errors.Is(err, domain.ErrInvalidResetToken) {
		t.Fatalf("unknown token: %v", err)
	}

	_ = svc.ForgotPassword(ctx, "a@b.co")
	hash := secret.Hash(mailer.Resets()[0].Token)
	row := store.Resets[hash]
	row.Expires = time.Now().Add(-time.Second)
	store.Resets[hash] = row
	if err := svc.ResetPassword(ctx, mailer.Resets()[0].Token, "brand-new-password"); !errors.Is(err, domain.ErrInvalidResetToken) {
		t.Fatalf("expired token: %v", err)
	}
}

func TestResetWithWeakPasswordDoesNotBurnTheToken(t *testing.T) {
	svc, _, mailer := setup(t)
	_ = svc.ForgotPassword(ctx, "a@b.co")
	tok := mailer.Resets()[0].Token

	if err := svc.ResetPassword(ctx, tok, "short"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("weak password: %v", err)
	}
	if err := svc.ResetPassword(ctx, tok, "brand-new-password"); err != nil {
		t.Fatalf("token should still be usable after a rejected password: %v", err)
	}
}

func TestLoginRejectsOversizedInputWithoutLookup(t *testing.T) {
	svc, store, _ := setup(t)
	store.Failures["GetUserByEmail"] = errors.New("must not be reached")
	for name, args := range map[string][2]string{
		"long password": {"a@b.co", strings.Repeat("x", 73)},
		"empty":         {"", ""},
		"long email":    {strings.Repeat("a", 300) + "@b.co", "correct-horse"},
	} {
		if _, err := svc.Login(ctx, args[0], args[1]); !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
