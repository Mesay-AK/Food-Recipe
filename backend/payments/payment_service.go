// Package payments implements recipe purchases through Chapa.
//
// Flow: the server prices the purchase and stores it as "pending" under a random
// tx_ref, then sends the buyer to Chapa. A purchase only becomes "success" after
// the server itself asks Chapa to verify the transaction and the amount/currency
// match. The webhook and the buyer's return-verify both go through Finalize, so
// neither can mark a purchase paid on its own say-so.
package payments

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"food-recipe/config"
	"food-recipe/database"
	"food-recipe/handler"
	"food-recipe/models"
)

const (
	chapaBase = "https://api.chapa.co/v1"
	currency  = "ETB"
)

var (
	ErrNotForSale       = errors.New("recipe is not for sale")
	ErrOwnRecipe        = errors.New("you cannot buy your own recipe")
	ErrAlreadyPurchased = errors.New("recipe already purchased")
	ErrAmountMismatch   = errors.New("paid amount does not match the purchase")
)

var (
	cfg        *config.Config
	httpClient = &http.Client{Timeout: 20 * time.Second}
)

// Configure must be called once at startup.
func Configure(c *config.Config) { cfg = c }

// StartPurchase prices and records a purchase and returns Chapa's checkout URL.
func StartPurchase(userID string, recipeID int) (string, error) {
	recipe, err := database.GetRecipe(recipeID)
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
	owned, err := database.HasSuccessfulPurchase(userID, recipeID)
	if err != nil {
		return "", err
	}
	if owned {
		return "", ErrAlreadyPurchased
	}

	user, err := database.GetUserByID(userID)
	if err != nil {
		return "", err
	}

	suffix, err := handler.RandomHex(12)
	if err != nil {
		return "", err
	}
	txRef := "bp-" + suffix
	amount := price.FloatString(2)

	if err := database.InsertPendingPurchase(models.Purchase{
		UserID: userID, RecipeID: int64(recipeID), Amount: amount, TxRef: txRef,
	}); err != nil {
		return "", err
	}

	return initializeCheckout(models.ChapaInitRequest{
		Amount: amount, Currency: currency, Email: user.Email, FirstName: user.Name,
		TxRef: txRef, CallbackURL: cfg.ChapaCallbackURL, ReturnURL: cfg.ChapaReturnURL,
	})
}

func initializeCheckout(payload models.ChapaInitRequest) (string, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, chapaBase+"/transaction/initialize", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.ChapaSecretKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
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

// Finalize asks Chapa for the authoritative state of txRef and updates the purchase.
// It is idempotent and returns the purchase's resulting status.
func Finalize(txRef string) (string, error) {
	purchase, err := database.GetPurchaseByTxRef(txRef)
	if err != nil {
		return "", err
	}
	if purchase.Status != "pending" {
		return purchase.Status, nil
	}

	status, paid, currencyGot, err := chapaVerify(txRef)
	if err != nil {
		return "", err
	}

	switch status {
	case "success":
		if currencyGot != currency || !amountsEqual(paid, purchase.Amount) {
			log.Printf("payment %s: amount mismatch (paid %q %s, expected %q %s)", txRef, paid, currencyGot, purchase.Amount, currency)
			return "", ErrAmountMismatch
		}
		if _, err := database.SetPendingPurchaseStatus(txRef, "success"); err != nil {
			return "", err
		}
		return "success", nil
	case "failed", "cancelled":
		if _, err := database.SetPendingPurchaseStatus(txRef, "failed"); err != nil {
			return "", err
		}
		return "failed", nil
	default: // still pending at Chapa
		return "pending", nil
	}
}

func chapaVerify(txRef string) (status, amount, curr string, err error) {
	req, err := http.NewRequest(http.MethodGet, chapaBase+"/transaction/verify/"+url.PathEscape(txRef), nil)
	if err != nil {
		return "", "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.ChapaSecretKey)

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", "", "", err
	}
	defer resp.Body.Close()

	var out models.ChapaVerifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", "", fmt.Errorf("decoding chapa verify (status %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || out.Status != "success" {
		// Chapa answers non-200 for unknown references; treat as "not paid (yet)".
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
// computed with the webhook secret configured in the Chapa dashboard. Either
// signature header Chapa documents is accepted.
func VerifyWebhookSignature(body []byte, headers http.Header) bool {
	if cfg == nil || cfg.ChapaWebhookSecret == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(cfg.ChapaWebhookSecret))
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
