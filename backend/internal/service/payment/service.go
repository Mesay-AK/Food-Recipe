// Package payment implements recipe purchases.
//
// Flow: the server prices the purchase and stores it as "pending" under a random
// tx_ref, then sends the buyer to the payment gateway. A purchase only becomes "success"
// after the server itself asks the gateway to verify the transaction and the
// amount/currency match. The gateway's webhook and the buyer's return-verify both go
// through Finalize, so neither can mark a purchase paid on its own say-so.
package payment

import (
	"context"
	"log/slog"
	"math/big"
	"net/http"
	"strings"

	"food-recipe/internal/domain"
	"food-recipe/internal/pkg/secret"
)

const currency = "ETB"

// Store is the persistence the service needs.
type Store interface {
	GetRecipe(ctx context.Context, recipeID int) (domain.Recipe, error)
	HasSuccessfulPurchase(ctx context.Context, userID string, recipeID int) (bool, error)
	GetUserByID(ctx context.Context, id string) (domain.User, error)
	InsertPendingPurchase(ctx context.Context, p domain.Purchase) error
	GetPurchaseByTxRef(ctx context.Context, txRef string) (domain.Purchase, error)
	// SetPendingPurchaseStatus moves a purchase out of "pending" and reports whether
	// this call did it (false if it was no longer pending).
	SetPendingPurchaseStatus(ctx context.Context, txRef string, status domain.PurchaseStatus) (bool, error)
}

// Gateway is the payment provider.
type Gateway interface {
	// Initialize starts a payment and returns the URL to send the customer to.
	Initialize(ctx context.Context, c domain.Checkout) (checkoutURL string, err error)
	// Verify returns the provider's authoritative state of the transaction.
	Verify(ctx context.Context, txRef string) (domain.Transaction, error)
	// VerifySignature authenticates a webhook call from the provider.
	VerifySignature(body []byte, headers http.Header) bool
}

// Config holds the per-checkout URLs.
type Config struct {
	CallbackURL string // optional: where the provider posts notifications
	ReturnURL   string // where the buyer lands after paying
}

type Service struct {
	store   Store
	gateway Gateway
	cfg     Config
}

func NewService(store Store, gateway Gateway, cfg Config) *Service {
	return &Service{store: store, gateway: gateway, cfg: cfg}
}

// Started is the result of starting a purchase. The caller sends the buyer to
// CheckoutURL and later asks to verify TxRef.
type Started struct {
	CheckoutURL string
	TxRef       string
}

// StartPurchase prices and records a purchase and returns the gateway's checkout URL
// together with the purchase's reference.
func (s *Service) StartPurchase(ctx context.Context, userID string, recipeID int) (Started, error) {
	recipe, err := s.store.GetRecipe(ctx, recipeID)
	if err != nil {
		return Started{}, err
	}
	price, ok := new(big.Rat).SetString(strings.TrimSpace(recipe.Price))
	if !ok || price.Sign() <= 0 {
		return Started{}, domain.ErrNotForSale
	}
	if recipe.OwnerID == userID {
		return Started{}, domain.ErrOwnRecipe
	}
	owned, err := s.store.HasSuccessfulPurchase(ctx, userID, recipeID)
	if err != nil {
		return Started{}, err
	}
	if owned {
		return Started{}, domain.ErrAlreadyPurchased
	}

	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return Started{}, err
	}

	suffix, err := secret.RandomHex(12)
	if err != nil {
		return Started{}, err
	}
	txRef := "bp-" + suffix
	amount := price.FloatString(2)

	if err := s.store.InsertPendingPurchase(ctx, domain.Purchase{
		UserID: userID, RecipeID: recipeID, Amount: amount, TxRef: txRef,
	}); err != nil {
		return Started{}, err
	}

	checkoutURL, err := s.gateway.Initialize(ctx, domain.Checkout{
		Amount: amount, Currency: currency, Email: user.Email, FirstName: user.Name,
		TxRef: txRef, CallbackURL: s.cfg.CallbackURL, ReturnURL: s.cfg.ReturnURL,
	})
	if err != nil {
		return Started{}, err
	}
	return Started{CheckoutURL: checkoutURL, TxRef: txRef}, nil
}

// VerifyForUser lets a buyer confirm their own purchase. Unknown references and other
// people's purchases are indistinguishable (both domain.ErrNotFound).
func (s *Service) VerifyForUser(ctx context.Context, userID, txRef string) (domain.PurchaseStatus, error) {
	purchase, err := s.store.GetPurchaseByTxRef(ctx, txRef)
	if err != nil {
		return "", err
	}
	if purchase.UserID != userID {
		return "", domain.ErrNotFound
	}
	return s.Finalize(ctx, txRef)
}

// Finalize asks the gateway for the authoritative state of txRef and updates the
// purchase. It is idempotent and returns the purchase's resulting status.
func (s *Service) Finalize(ctx context.Context, txRef string) (domain.PurchaseStatus, error) {
	purchase, err := s.store.GetPurchaseByTxRef(ctx, txRef)
	if err != nil {
		return "", err
	}
	if purchase.Status != domain.PurchasePending {
		return purchase.Status, nil
	}

	tx, err := s.gateway.Verify(ctx, txRef)
	if err != nil {
		return "", err
	}

	switch tx.Status {
	case domain.TransactionPaid:
		if tx.Currency != currency || !amountsEqual(tx.Amount, purchase.Amount) {
			slog.WarnContext(ctx, "payment amount mismatch", "tx_ref", txRef,
				"paid", tx.Amount, "paid_currency", tx.Currency, "expected", purchase.Amount, "expected_currency", currency)
			return "", domain.ErrAmountMismatch
		}
		if _, err := s.store.SetPendingPurchaseStatus(ctx, txRef, domain.PurchaseSuccess); err != nil {
			return "", err
		}
		return domain.PurchaseSuccess, nil
	case domain.TransactionFailed:
		if _, err := s.store.SetPendingPurchaseStatus(ctx, txRef, domain.PurchaseFailed); err != nil {
			return "", err
		}
		return domain.PurchaseFailed, nil
	default: // still pending at the gateway
		return domain.PurchasePending, nil
	}
}

// VerifyWebhook authenticates a notification from the gateway.
func (s *Service) VerifyWebhook(body []byte, headers http.Header) bool {
	return s.gateway.VerifySignature(body, headers)
}

// amountsEqual compares two decimal strings exactly.
func amountsEqual(a, b string) bool {
	x, ok1 := new(big.Rat).SetString(strings.TrimSpace(a))
	y, ok2 := new(big.Rat).SetString(strings.TrimSpace(b))
	return ok1 && ok2 && x.Cmp(y) == 0
}
