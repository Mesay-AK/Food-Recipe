package payments

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"food-recipe/internal/database"
	"food-recipe/internal/models"
)

var ctx = context.Background()

type memStore struct {
	mu        sync.Mutex
	recipes   map[int]database.Recipe
	users     map[string]models.User
	purchases map[string]*models.Purchase // by tx_ref
}

func newStore() *memStore {
	return &memStore{
		recipes: map[int]database.Recipe{
			1: {ID: 1, Title: "Doro Wat", OwnerID: "chef", Price: "150"},
			2: {ID: 2, Title: "Free salad", OwnerID: "chef", Price: "0"},
			3: {ID: 3, Title: "Own recipe", OwnerID: "buyer", Price: "50.5"},
		},
		users:     map[string]models.User{"buyer": {ID: "buyer", Name: "Buyer", Email: "buyer@x.co"}},
		purchases: map[string]*models.Purchase{},
	}
}

func (m *memStore) GetRecipe(_ context.Context, id int) (database.Recipe, error) {
	if r, ok := m.recipes[id]; ok {
		return r, nil
	}
	return database.Recipe{}, database.ErrNotFound
}
func (m *memStore) HasSuccessfulPurchase(_ context.Context, userID string, recipeID int) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.purchases {
		if p.UserID == userID && p.RecipeID == int64(recipeID) && p.Status == "success" {
			return true, nil
		}
	}
	return false, nil
}
func (m *memStore) GetUserByID(_ context.Context, id string) (models.User, error) {
	if u, ok := m.users[id]; ok {
		return u, nil
	}
	return models.User{}, database.ErrUserNotFound
}
func (m *memStore) InsertPendingPurchase(_ context.Context, p models.Purchase) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p.Status = "pending"
	m.purchases[p.TxRef] = &p
	return nil
}
func (m *memStore) GetPurchaseByTxRef(_ context.Context, ref string) (models.Purchase, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.purchases[ref]; ok {
		return *p, nil
	}
	return models.Purchase{}, database.ErrNotFound
}
func (m *memStore) SetPendingPurchaseStatus(_ context.Context, ref, status string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.purchases[ref]; ok && p.Status == "pending" {
		p.Status = status
		return true, nil
	}
	return false, nil
}

// fakeChapa answers initialize and verify; what verify reports is controlled by the test.
type fakeChapa struct {
	srv        *httptest.Server
	verifyBody func(txRef string) (int, map[string]interface{})
	initCalls  []map[string]interface{}
	verifyHits int
	authHeader string
}

func newChapa(t *testing.T) *fakeChapa {
	f := &fakeChapa{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.authHeader = r.Header.Get("Authorization")
		switch {
		case r.URL.Path == "/transaction/initialize":
			var body map[string]interface{}
			json.NewDecoder(r.Body).Decode(&body)
			f.initCalls = append(f.initCalls, body)
			json.NewEncoder(w).Encode(map[string]interface{}{"status": "success", "data": map[string]string{"checkout_url": "https://chapa.test/pay/" + body["tx_ref"].(string)}})
		case strings.HasPrefix(r.URL.Path, "/transaction/verify/"):
			f.verifyHits++
			code, body := f.verifyBody(strings.TrimPrefix(r.URL.Path, "/transaction/verify/"))
			w.WriteHeader(code)
			json.NewEncoder(w).Encode(body)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func verifyReply(status, amount, curr string) func(string) (int, map[string]interface{}) {
	return func(ref string) (int, map[string]interface{}) {
		return 200, map[string]interface{}{"status": "success", "data": map[string]interface{}{"tx_ref": ref, "status": status, "amount": amount, "currency": curr}}
	}
}

func setup(t *testing.T) (*Service, *memStore, *fakeChapa) {
	store, chapa := newStore(), newChapa(t)
	svc := NewService(store, Config{SecretKey: "sk", WebhookSecret: "whsec", ReturnURL: "https://x.test/done", BaseURL: chapa.srv.URL})
	return svc, store, chapa
}

func start(t *testing.T, svc *Service, store *memStore) string {
	t.Helper()
	url, err := svc.StartPurchase(ctx, "buyer", 1)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimPrefix(url, "https://chapa.test/pay/")
}

func TestStartPurchase(t *testing.T) {
	svc, store, chapa := setup(t)

	ref := start(t, svc, store)
	p := store.purchases[ref]
	if p == nil || p.Status != "pending" || p.Amount != "150.00" || p.UserID != "buyer" || p.RecipeID != 1 {
		t.Fatalf("pending purchase not recorded correctly: %+v", p)
	}
	if !strings.HasPrefix(ref, "bp-") || len(ref) < 20 {
		t.Fatalf("tx_ref should be random and unguessable: %q", ref)
	}
	sent := chapa.initCalls[0]
	if sent["amount"] != "150.00" || sent["currency"] != "ETB" || sent["email"] != "buyer@x.co" || sent["return_url"] != "https://x.test/done" {
		t.Fatalf("chapa payload: %v", sent)
	}
	if chapa.authHeader != "Bearer sk" {
		t.Fatalf("auth header: %q", chapa.authHeader)
	}

	if ref2 := start(t, svc, store); ref2 == ref {
		t.Fatal("tx_ref reused")
	}
}

func TestStartPurchaseRules(t *testing.T) {
	svc, store, _ := setup(t)
	cases := []struct {
		name     string
		user     string
		recipeID int
		want     error
	}{
		{"free recipe", "buyer", 2, ErrNotForSale},
		{"own recipe", "buyer", 3, ErrOwnRecipe},
		{"missing recipe", "buyer", 99, database.ErrNotFound},
	}
	for _, c := range cases {
		if _, err := svc.StartPurchase(ctx, c.user, c.recipeID); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v want %v", c.name, err, c.want)
		}
	}
	if len(store.purchases) != 0 {
		t.Fatal("rejected purchases must not leave pending rows")
	}

	ref := start(t, svc, store)
	store.purchases[ref].Status = "success"
	if _, err := svc.StartPurchase(ctx, "buyer", 1); !errors.Is(err, ErrAlreadyPurchased) {
		t.Fatalf("repurchase: %v", err)
	}
}

func TestFinalizeSuccessIsIdempotent(t *testing.T) {
	svc, store, chapa := setup(t)
	ref := start(t, svc, store)
	chapa.verifyBody = verifyReply("success", "150", "ETB") // "150" vs stored "150.00" must still match

	for i := 0; i < 3; i++ {
		if status, err := svc.Finalize(ctx, ref); err != nil || status != "success" {
			t.Fatalf("call %d: %q %v", i, status, err)
		}
	}
	if chapa.verifyHits != 1 {
		t.Fatalf("finished purchases must not call Chapa again, hits=%d", chapa.verifyHits)
	}
}

func TestFinalizeRejectsWrongAmountOrCurrency(t *testing.T) {
	for name, reply := range map[string]func(string) (int, map[string]interface{}){
		"underpaid":      verifyReply("success", "1.00", "ETB"),
		"wrong currency": verifyReply("success", "150.00", "USD"),
		"garbage amount": verifyReply("success", "lots", "ETB"),
	} {
		t.Run(name, func(t *testing.T) {
			svc, store, chapa := setup(t)
			ref := start(t, svc, store)
			chapa.verifyBody = reply
			if _, err := svc.Finalize(ctx, ref); !errors.Is(err, ErrAmountMismatch) {
				t.Fatalf("got %v", err)
			}
			if store.purchases[ref].Status != "pending" {
				t.Fatal("a mismatched payment must not be marked paid")
			}
		})
	}
}

func TestFinalizeStates(t *testing.T) {
	svc, store, chapa := setup(t)

	ref := start(t, svc, store)
	chapa.verifyBody = verifyReply("pending", "150", "ETB")
	if s, err := svc.Finalize(ctx, ref); err != nil || s != "pending" || store.purchases[ref].Status != "pending" {
		t.Fatalf("pending at chapa: %q %v", s, err)
	}

	chapa.verifyBody = verifyReply("failed", "150", "ETB")
	if s, err := svc.Finalize(ctx, ref); err != nil || s != "failed" || store.purchases[ref].Status != "failed" {
		t.Fatalf("failed: %q %v", s, err)
	}

	// Chapa not knowing the reference is an error, never a success.
	ref2 := start(t, svc, store)
	chapa.verifyBody = func(string) (int, map[string]interface{}) {
		return 400, map[string]interface{}{"status": "failed", "message": "Transaction not found"}
	}
	if _, err := svc.Finalize(ctx, ref2); err == nil || store.purchases[ref2].Status != "pending" {
		t.Fatalf("unknown at chapa: %v", err)
	}

	if _, err := svc.Finalize(ctx, "bp-unknown"); !errors.Is(err, database.ErrNotFound) {
		t.Fatalf("unknown ref: %v", err)
	}
}

func TestVerifyForUserHidesOtherPeoplesPurchases(t *testing.T) {
	svc, store, chapa := setup(t)
	ref := start(t, svc, store)
	chapa.verifyBody = verifyReply("success", "150", "ETB")

	if _, err := svc.VerifyForUser(ctx, "someone-else", ref); !errors.Is(err, database.ErrNotFound) {
		t.Fatalf("other user: %v", err)
	}
	if chapa.verifyHits != 0 || store.purchases[ref].Status != "pending" {
		t.Fatal("a non-owner must not trigger verification")
	}
	if s, err := svc.VerifyForUser(ctx, "buyer", ref); err != nil || s != "success" {
		t.Fatalf("owner: %q %v", s, err)
	}
}

func sign(secret string, body []byte) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

func TestVerifyWebhookSignature(t *testing.T) {
	svc, _, _ := setup(t)
	body := []byte(`{"tx_ref":"bp-1"}`)

	h := http.Header{}
	h.Set("X-Chapa-Signature", sign("whsec", body))
	if !svc.VerifyWebhookSignature(body, h) {
		t.Fatal("valid signature rejected")
	}
	h = http.Header{}
	h.Set("Chapa-Signature", sign("whsec", body))
	if !svc.VerifyWebhookSignature(body, h) {
		t.Fatal("valid Chapa-Signature rejected")
	}

	bad := http.Header{}
	bad.Set("X-Chapa-Signature", sign("other", body))
	if svc.VerifyWebhookSignature(body, bad) {
		t.Fatal("wrong secret accepted")
	}
	if svc.VerifyWebhookSignature([]byte(`{"tx_ref":"bp-2"}`), h) {
		t.Fatal("tampered body accepted")
	}
	if svc.VerifyWebhookSignature(body, http.Header{}) {
		t.Fatal("missing header accepted")
	}

	noSecret := NewService(newStore(), Config{})
	empty := http.Header{}
	empty.Set("X-Chapa-Signature", sign("", body))
	if noSecret.VerifyWebhookSignature(body, empty) {
		t.Fatal("empty secret must reject everything")
	}
}

func TestAmountsEqual(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"100", "100.00", true},
		{"100.50", "100.5", true},
		{"99.99", "100.00", false},
		{"abc", "100", false},
		{"", "", false},
	}
	for _, c := range cases {
		if got := amountsEqual(c.a, c.b); got != c.want {
			t.Errorf("amountsEqual(%q,%q)=%v want %v", c.a, c.b, got, c.want)
		}
	}
}
