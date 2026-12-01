package auth

import (
	"context"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"strings"
	"sync"
	"testing"
	"time"

	"food-recipe/internal/database"
	"food-recipe/internal/models"
	"food-recipe/internal/token"
)

// memStore is an in-memory Store with the same semantics as the Hasura-backed one.
type memStore struct {
	mu       sync.Mutex
	users    map[string]models.User // by id
	refresh  map[string]string      // token hash -> user id
	resets   map[string]resetRow    // token hash -> row
	failures map[string]error       // method name -> injected error
}

type resetRow struct {
	userID  string
	expires time.Time
}

func newMemStore() *memStore {
	return &memStore{users: map[string]models.User{}, refresh: map[string]string{}, resets: map[string]resetRow{}, failures: map[string]error{}}
}

func (m *memStore) fail(name string) error { return m.failures[name] }

func (m *memStore) GetUserByEmail(_ context.Context, email string) (models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.fail("GetUserByEmail"); err != nil {
		return models.User{}, err
	}
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return models.User{}, database.ErrUserNotFound
}

func (m *memStore) GetUserByID(_ context.Context, id string) (models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u, ok := m.users[id]; ok {
		return u, nil
	}
	return models.User{}, database.ErrUserNotFound
}

func (m *memStore) InsertUser(_ context.Context, u models.User) (models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u.ID = "user-" + u.Email
	m.users[u.ID] = u
	return u, nil
}

func (m *memStore) StoreRefreshToken(_ context.Context, userID, hash string, _ time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refresh[hash] = userID
	return nil
}

func (m *memStore) RevokeAllRefreshTokens(_ context.Context, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for h, owner := range m.refresh {
		if owner == userID {
			delete(m.refresh, h)
		}
	}
	return nil
}

func (m *memStore) DeleteRefreshToken(_ context.Context, hash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.refresh, hash)
	return nil
}

func (m *memStore) ConsumeRefreshToken(_ context.Context, hash string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	uid, ok := m.refresh[hash]
	if !ok {
		return "", database.ErrInvalidRefreshToken
	}
	delete(m.refresh, hash)
	return uid, nil
}

func (m *memStore) StorePasswordResetRequest(_ context.Context, userID, hash string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.resets[hash] = resetRow{userID, time.Now().Add(ttl)}
	return nil
}

func (m *memStore) ConsumePasswordResetToken(_ context.Context, hash string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.resets[hash]
	delete(m.resets, hash)
	if !ok || time.Now().After(row.expires) {
		return "", database.ErrInvalidResetToken
	}
	return row.userID, nil
}

func (m *memStore) UpdateUserPassword(_ context.Context, userID, hashed string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[userID]
	if !ok {
		return database.ErrUserNotFound
	}
	u.Password = hashed
	m.users[userID] = u
	return nil
}

type fakeMailer struct {
	mu   sync.Mutex
	sent []struct{ to, token string }
}

func (f *fakeMailer) SendPasswordReset(_ context.Context, to, tok string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, struct{ to, token string }{to, tok})
	return nil
}

func setup(t *testing.T) (*Service, *memStore, *fakeMailer) {
	t.Helper()
	tm, err := token.NewManager(strings.Repeat("a", 32), strings.Repeat("b", 32))
	if err != nil {
		t.Fatal(err)
	}
	store, mailer := newMemStore(), &fakeMailer{}
	svc, err := NewService(store, tm, mailer, WithBcryptCost(bcrypt.MinCost))
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Register(context.Background(), "Abebe", "a@b.co", "correct-horse"); err != nil {
		t.Fatal(err)
	}
	return svc, store, mailer
}

var ctx = context.Background()

func TestRegister(t *testing.T) {
	svc, store, _ := setup(t)

	if err := svc.Register(ctx, "Other", "A@B.CO ", "correct-horse"); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("duplicate (case/space-insensitive) not detected: %v", err)
	}
	for name, args := range map[string][3]string{
		"short name":     {"ab", "x@y.co", "correct-horse"},
		"bad email":      {"Abebe", "nope", "correct-horse"},
		"short password": {"Abebe", "x@y.co", "short"},
		"long password":  {"Abebe", "x@y.co", strings.Repeat("x", 73)},
	} {
		if err := svc.Register(ctx, args[0], args[1], args[2]); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: %v", name, err)
		}
	}

	// A lookup failure must not be mistaken for "email is free".
	store.failures["GetUserByEmail"] = errors.New("hasura down")
	if err := svc.Register(ctx, "Newuser", "new@b.co", "correct-horse"); err == nil || errors.Is(err, ErrEmailTaken) {
		t.Fatalf("outage should surface as an error: %v", err)
	}
	store.failures = map[string]error{}
	if len(store.users) != 1 {
		t.Fatal("no user should have been created by failed registrations")
	}

	// The password is stored hashed, and the role can't be chosen by the client.
	for _, u := range store.users {
		if u.Password == "correct-horse" || u.Role != "user" {
			t.Fatalf("stored user: %+v", u)
		}
	}
}

func TestLogin(t *testing.T) {
	svc, store, _ := setup(t)

	access, refresh, err := svc.Login(ctx, " A@B.co", "correct-horse")
	if err != nil || access == "" || refresh == "" {
		t.Fatalf("login: %v", err)
	}
	if _, plaintext := store.refresh[refresh]; plaintext || len(store.refresh) != 1 {
		t.Fatal("refresh token must be stored hashed")
	}
	if _, ok := store.refresh[token.Hash(refresh)]; !ok {
		t.Fatal("hash of token not stored")
	}

	for name, args := range map[string][2]string{
		"wrong password": {"a@b.co", "wrong-password"},
		"unknown user":   {"nobody@b.co", "correct-horse"},
	} {
		if _, _, err := svc.Login(ctx, args[0], args[1]); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("%s: %v", name, err)
		}
	}

	store.failures["GetUserByEmail"] = errors.New("hasura down")
	if _, _, err := svc.Login(ctx, "a@b.co", "correct-horse"); err == nil || errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("outage must not look like bad credentials: %v", err)
	}
}

func TestRefreshRotatesAndDetectsReplay(t *testing.T) {
	svc, store, _ := setup(t)
	_, r1, _ := svc.Login(ctx, "a@b.co", "correct-horse")
	_, other, _ := svc.Login(ctx, "a@b.co", "correct-horse") // second device
	if len(store.refresh) != 2 {
		t.Fatalf("expected 2 concurrent sessions, have %d", len(store.refresh))
	}

	access, r2, err := svc.Refresh(ctx, r1)
	if err != nil || access == "" || r2 == "" || r2 == r1 {
		t.Fatalf("rotation failed: %v", err)
	}

	// Presenting the already-used token again is replay: rejected, and it revokes every
	// session, including the rotated one and the other device's.
	if _, _, err := svc.Refresh(ctx, r1); !errors.Is(err, database.ErrInvalidRefreshToken) {
		t.Fatalf("replay not rejected: %v", err)
	}
	if len(store.refresh) != 0 {
		t.Fatalf("sessions should be revoked after replay, have %d", len(store.refresh))
	}
	for name, tok := range map[string]string{"rotated": r2, "other device": other} {
		if _, _, err := svc.Refresh(ctx, tok); !errors.Is(err, database.ErrInvalidRefreshToken) {
			t.Errorf("%s token must be revoked after replay: %v", name, err)
		}
	}
}

func TestRefreshRejectsAccessTokenAndGarbage(t *testing.T) {
	svc, _, _ := setup(t)
	access, _, _ := svc.Login(ctx, "a@b.co", "correct-horse")
	for _, tok := range []string{access, "garbage", ""} {
		if _, _, err := svc.Refresh(ctx, tok); !errors.Is(err, database.ErrInvalidRefreshToken) {
			t.Errorf("%q accepted: %v", tok, err)
		}
	}
}

func TestRefreshForDeletedUser(t *testing.T) {
	svc, store, _ := setup(t)
	_, r, _ := svc.Login(ctx, "a@b.co", "correct-horse")
	store.users = map[string]models.User{}
	if _, _, err := svc.Refresh(ctx, r); !errors.Is(err, database.ErrInvalidRefreshToken) {
		t.Fatalf("deleted user kept their session: %v", err)
	}
}

func TestLogoutInvalidatesRefreshToken(t *testing.T) {
	svc, _, _ := setup(t)
	_, r, _ := svc.Login(ctx, "a@b.co", "correct-horse")
	if err := svc.Logout(ctx, r); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Refresh(ctx, r); !errors.Is(err, database.ErrInvalidRefreshToken) {
		t.Fatalf("token still valid after logout: %v", err)
	}
}

func TestPasswordResetFlow(t *testing.T) {
	svc, store, mailer := setup(t)
	_, session, _ := svc.Login(ctx, "a@b.co", "correct-horse")

	// Unknown addresses look identical to the caller and send nothing.
	if err := svc.ForgotPassword(ctx, "nobody@b.co"); err != nil || len(mailer.sent) != 0 {
		t.Fatalf("unknown email: err=%v sent=%d", err, len(mailer.sent))
	}

	if err := svc.ForgotPassword(ctx, "A@b.co"); err != nil || len(mailer.sent) != 1 {
		t.Fatalf("forgot: %v sent=%d", err, len(mailer.sent))
	}
	raw := mailer.sent[0].token
	if _, plaintext := store.resets[raw]; plaintext {
		t.Fatal("reset token must be stored hashed")
	}

	if err := svc.ResetPassword(ctx, raw, "brand-new-password"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Login(ctx, "a@b.co", "correct-horse"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatal("old password still works")
	}
	if _, _, err := svc.Login(ctx, "a@b.co", "brand-new-password"); err != nil {
		t.Fatalf("new password rejected: %v", err)
	}
	if _, _, err := svc.Refresh(ctx, session); !errors.Is(err, database.ErrInvalidRefreshToken) {
		t.Fatal("existing sessions must be revoked by a password reset")
	}

	// Single use.
	if err := svc.ResetPassword(ctx, raw, "another-password"); !errors.Is(err, database.ErrInvalidResetToken) {
		t.Fatalf("reset token reusable: %v", err)
	}
}

func TestResetRejectsExpiredAndUnknownTokens(t *testing.T) {
	svc, store, mailer := setup(t)
	if err := svc.ResetPassword(ctx, "never-issued", "brand-new-password"); !errors.Is(err, database.ErrInvalidResetToken) {
		t.Fatalf("unknown token: %v", err)
	}

	_ = svc.ForgotPassword(ctx, "a@b.co")
	hash := token.Hash(mailer.sent[0].token)
	row := store.resets[hash]
	row.expires = time.Now().Add(-time.Second)
	store.resets[hash] = row
	if err := svc.ResetPassword(ctx, mailer.sent[0].token, "brand-new-password"); !errors.Is(err, database.ErrInvalidResetToken) {
		t.Fatalf("expired token: %v", err)
	}
}
