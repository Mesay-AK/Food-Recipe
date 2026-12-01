// Package payments implements recipe purchases through Chapa.
//
// Flow: the server prices the purchase and stores it as "pending" under a random
// tx_ref, then sends the buyer to Chapa. A purchase only becomes "success" after the
// server itself asks Chapa to verify the transaction and the amount/currency match.
// The webhook and the buyer's return-verify both go through Finalize, so neither can
// mark a purchase paid on its own say-so.
package payments

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"food-recipe/internal/database"
	"food-recipe/internal/models"
	"food-recipe/internal/token"
)

const (
	DefaultChapaBase = "https://api.chapa.co/v1"
	currency         = "ETB"
)

var (
	ErrNotForSale       = errors.New("recipe is not for sale")
	ErrOwnRecipe        = errors.New("you cannot buy your own recipe")
	ErrAlreadyPurchased = errors.New("recipe already purchased")
	ErrAmountMismatch   = errors.New("paid amount does not match the purchase")
)

// Store is the persistence the service needs. *database.Client satisfies it.
type Store interface {
	GetRecipe(ctx context.Context, recipeID int) (database.Recipe, error)
	HasSuccessfulPurchase(ctx context.Context, userID string, recipeID int) (bool, error)
	GetUserByID(ctx context.Context, id string) (models.User, error)
	InsertPendingPurchase(ctx context.Context, p models.Purchase) error
	GetPurchaseByTxRef(ctx context.Context, txRef string) (models.Purchase, error)
	SetPendingPurchaseStatus(ctx context.Context, txRef, status string) (bool, error)
}

type Config struct {
	SecretKey     string
	WebhookSecret string
	CallbackURL   string // optional
	ReturnURL     string
	BaseURL       string // Chapa API base; defaults to DefaultChapaBase (overridable in tests)
}

type Service struct {
	store Store
	cfg   Config
	http  *http.Client
}

func NewService(store Store, cfg Config) *Service {
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultChapaBase
	}
	return &Service{store: store, cfg: cfg, http: &http.Client{Timeout: 20 * time.Second}}
}

// StartPurchase prices and records a purchase and returns Chapa's checkout URL.
func (s *Service) StartPurchase(ctx context.Context, userID string, recipeID int) (string, error) {
	recipe, err := s.store.GetRecipe(ctx, recipeID)
	if err != nil {
		return "", err
	}
	price, ok := new(big.Rat).SetString(strings.TrimSpace(recipe.Price))
	if !ok || price.Sign() <= 0 {
		return "", ErrNotForSale
	}
	if recipe.OwnerID == userID {
		return "", ErrOwnRecipe
	}
	owned, err := s.store.HasSuccessfulPurchase(ctx, userID, recipeID)
	if err != nil {
		return "", err
	}
	if owned {
		return "", ErrAlreadyPurchased
	}

	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return "", err
	}

	suffix, err := token.RandomHex(12)
	if err != nil {
		return "", err
	}
	txRef := "bp-" + suffix
	amount := price.FloatString(2)

	if err := s.store.InsertPendingPurchase(ctx, models.Purchase{
		UserID: userID, RecipeID: int64(recipeID), Amount: amount, TxRef: txRef,
	}); err != nil {
		return "", err
	}

	return s.initializeCheckout(ctx, models.ChapaInitRequest{
		Amount: amount, Currency: currency, Email: user.Email, FirstName: user.Name,
		TxRef: txRef, CallbackURL: s.cfg.CallbackURL, ReturnURL: s.cfg.ReturnURL,
	})
}

func (s *Service) initializeCheckout(ctx context.Context, payload models.ChapaInitRequest) (string, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.BaseURL+"/transaction/initialize", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.SecretKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var out models.ChapaInitResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("decoding chapa response (status %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || out.Status != "success" || out.Data.CheckoutURL == "" {
		return "", fmt.Errorf("chapa initialize failed (status %d): %s", resp.StatusCode, out.Message)
	}
	return out.Data.CheckoutURL, nil
}

// VerifyForUser lets a buyer confirm their own purchase. Unknown references and other
// people's purchases are indistinguishable (both database.ErrNotFound).
func (s *Service) VerifyForUser(ctx context.Context, userID, txRef string) (string, error) {
	purchase, err := s.store.GetPurchaseByTxRef(ctx, txRef)
	if err != nil {
		return "", err
	}
	if purchase.UserID != userID {
		return "", database.ErrNotFound
	}
	return s.Finalize(ctx, txRef)
}

// Finalize asks Chapa for the authoritative state of txRef and updates the purchase.
// It is idempotent and returns the purchase's resulting status.
func (s *Service) Finalize(ctx context.Context, txRef string) (string, error) {
	purchase, err := s.store.GetPurchaseByTxRef(ctx, txRef)
	if err != nil {
		return "", err
	}
	if purchase.Status != "pending" {
		return purchase.Status, nil
	}

	status, paid, paidCurrency, err := s.chapaVerify(ctx, txRef)
	if err != nil {
		return "", err
	}

	switch status {
	case "success":
		if paidCurrency != currency || !amountsEqual(paid, purchase.Amount) {
			slog.WarnContext(ctx, "payment amount mismatch", "tx_ref", txRef,
				"paid", paid, "paid_currency", paidCurrency, "expected", purchase.Amount, "expected_currency", currency)
			return "", ErrAmountMismatch
		}
		if _, err := s.store.SetPendingPurchaseStatus(ctx, txRef, "success"); err != nil {
			return "", err
		}
		return "success", nil
	case "failed", "cancelled":
		if _, err := s.store.SetPendingPurchaseStatus(ctx, txRef, "failed"); err != nil {
			return "", err
		}
		return "failed", nil
	default: // still pending at Chapa
		return "pending", nil
	}
}

func (s *Service) chapaVerify(ctx context.Context, txRef string) (status, amount, curr string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.BaseURL+"/transaction/verify/"+url.PathEscape(txRef), nil)
	if err != nil {
		return "", "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.SecretKey)

	resp, err := s.http.Do(req)
	if err != nil {
		return "", "", "", err
	}
	defer resp.Body.Close()

	var out models.ChapaVerifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", "", fmt.Errorf("decoding chapa verify (status %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || out.Status != "success" {
		// Chapa answers non-200 for unknown references.
		return "", "", "", fmt.Errorf("chapa verify failed (status %d): %s", resp.StatusCode, out.Message)
	}
	return out.Data.Status, fmt.Sprint(out.Data.Amount), out.Data.Currency, nil
}

// amountsEqual compares two decimal strings exactly.
func amountsEqual(a, b string) bool {
	x, ok1 := new(big.Rat).SetString(strings.TrimSpace(a))
	y, ok2 := new(big.Rat).SetString(strings.TrimSpace(b))
	return ok1 && ok2 && x.Cmp(y) == 0
}

// VerifyWebhookSignature checks Chapa's HMAC-SHA256 signature (hex) of the raw body,
// computed with the webhook secret configured in the Chapa dashboard. Either signature
// header Chapa documents is accepted.
func (s *Service) VerifyWebhookSignature(body []byte, headers http.Header) bool {
	if s.cfg.WebhookSecret == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(s.cfg.WebhookSecret))
	mac.Write(body)
	want := mac.Sum(nil)

	for _, name := range []string{"X-Chapa-Signature", "Chapa-Signature"} {
		got, err := hex.DecodeString(strings.TrimSpace(headers.Get(name)))
		if err == nil && hmac.Equal(got, want) {
			return true
		}
	}
	return false
}
