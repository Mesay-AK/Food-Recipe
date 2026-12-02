// Package chapa is the payment-gateway adapter for Chapa (https://chapa.co). It owns
// Chapa's wire format and webhook signature scheme and speaks domain types outwards.
package chapa

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"food-recipe/internal/domain"
)

const DefaultBaseURL = "https://api.chapa.co/v1"

type Config struct {
	SecretKey     string
	WebhookSecret string
	BaseURL       string // defaults to DefaultBaseURL (overridable in tests)
}

type Client struct {
	cfg  Config
	http *http.Client
}

func New(cfg Config) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}
	return &Client{cfg: cfg, http: &http.Client{Timeout: 20 * time.Second}}
}

type initRequest struct {
	Amount      string `json:"amount"`
	Currency    string `json:"currency"`
	Email       string `json:"email"`
	FirstName   string `json:"first_name,omitempty"`
	TxRef       string `json:"tx_ref"`
	CallbackURL string `json:"callback_url,omitempty"`
	ReturnURL   string `json:"return_url"`
}

type initResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    struct {
		CheckoutURL string `json:"checkout_url"`
	} `json:"data"`
}

type verifyResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    struct {
		Status   string `json:"status"`
		Currency string `json:"currency"`
		Amount   any    `json:"amount"` // Chapa sends a string or a number
	} `json:"data"`
}

// Initialize starts a payment and returns the URL to send the customer to.
func (c *Client) Initialize(ctx context.Context, co domain.Checkout) (string, error) {
	body, err := json.Marshal(initRequest{
		Amount: co.Amount, Currency: co.Currency, Email: co.Email, FirstName: co.FirstName,
		TxRef: co.TxRef, CallbackURL: co.CallbackURL, ReturnURL: co.ReturnURL,
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+"/transaction/initialize", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.SecretKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var out initResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("decoding chapa response (status %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || out.Status != "success" || out.Data.CheckoutURL == "" {
		return "", fmt.Errorf("chapa initialize failed (status %d): %s", resp.StatusCode, out.Message)
	}
	return out.Data.CheckoutURL, nil
}

// Verify asks Chapa for the authoritative state of a transaction.
func (c *Client) Verify(ctx context.Context, txRef string) (domain.Transaction, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.BaseURL+"/transaction/verify/"+url.PathEscape(txRef), nil)
	if err != nil {
		return domain.Transaction{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.SecretKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return domain.Transaction{}, err
	}
	defer resp.Body.Close()

	var out verifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return domain.Transaction{}, fmt.Errorf("decoding chapa verify (status %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || out.Status != "success" {
		// Chapa answers non-200 for unknown references.
		return domain.Transaction{}, fmt.Errorf("chapa verify failed (status %d): %s", resp.StatusCode, out.Message)
	}

	tx := domain.Transaction{Amount: fmt.Sprint(out.Data.Amount), Currency: out.Data.Currency}
	switch out.Data.Status {
	case "success":
		tx.Status = domain.TransactionPaid
	case "failed", "cancelled":
		tx.Status = domain.TransactionFailed
	default:
		tx.Status = domain.TransactionPending
	}
	return tx, nil
}

// VerifySignature checks Chapa's HMAC-SHA256 signature (hex) of the raw webhook body,
// computed with the webhook secret configured in the Chapa dashboard. Either signature
// header Chapa documents is accepted.
func (c *Client) VerifySignature(body []byte, headers http.Header) bool {
	if c.cfg.WebhookSecret == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(c.cfg.WebhookSecret))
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
