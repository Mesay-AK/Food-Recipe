package testutil

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"food-recipe/internal/domain"
)

// ---- mail ----

type SentReset struct{ To, Token string }
type SentMessage struct{ To, Subject, Body string }

// FakeMailer records what would have been sent.
type FakeMailer struct {
	mu       sync.Mutex
	resets   []SentReset
	messages []SentMessage
	SendErr  error // returned by Send (not by SendPasswordReset)
}

func (f *FakeMailer) SendPasswordReset(_ context.Context, to, token string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.resets = append(f.resets, SentReset{to, token})
	return nil
}

func (f *FakeMailer) Send(_ context.Context, to, subject, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.SendErr != nil {
		return f.SendErr
	}
	f.messages = append(f.messages, SentMessage{to, subject, body})
	return nil
}

func (f *FakeMailer) Resets() []SentReset {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]SentReset(nil), f.resets...)
}

func (f *FakeMailer) Messages() []SentMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]SentMessage(nil), f.messages...)
}

// ---- object storage ----

const objectBase = "https://objects.test/"

// FakeObjects is an in-memory object store.
type FakeObjects struct {
	mu   sync.Mutex
	live map[string]bool
	puts int

	// FailPutOn makes the Nth Put (1-based) fail; 0 means never.
	FailPutOn int
}

func NewFakeObjects() *FakeObjects { return &FakeObjects{live: map[string]bool{}} }

func (o *FakeObjects) Put(_ context.Context, name, _ string, r io.Reader) (string, error) {
	// Consume the stream like a real store, so reader errors (e.g. size limits) surface.
	if _, err := io.Copy(io.Discard, r); err != nil {
		return "", err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.puts++
	if o.FailPutOn == o.puts {
		return "", errors.New("object store unavailable")
	}
	o.live[name] = true
	return objectBase + name, nil
}

func (o *FakeObjects) Delete(_ context.Context, url string) error {
	name, ok := strings.CutPrefix(url, objectBase)
	if !ok {
		return fmt.Errorf("foreign url %q", url)
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.live, name)
	return nil
}

// Count is the number of objects currently stored.
func (o *FakeObjects) Count() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.live)
}

// ---- payment gateway ----

// FakeGateway stands in for the payment gateway in service tests. Set Tx to choose what
// Verify reports.
type FakeGateway struct {
	mu          sync.Mutex
	Tx          domain.Transaction
	VerifyErr   error
	InitErr     error
	Checkouts   []domain.Checkout
	VerifyHits  int
	SignatureOK bool
}

func (g *FakeGateway) Initialize(_ context.Context, c domain.Checkout) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.InitErr != nil {
		return "", g.InitErr
	}
	g.Checkouts = append(g.Checkouts, c)
	return "https://chapa.test/pay/" + c.TxRef, nil
}

func (g *FakeGateway) Verify(context.Context, string) (domain.Transaction, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.VerifyHits++
	return g.Tx, g.VerifyErr
}

func (g *FakeGateway) VerifySignature([]byte, http.Header) bool { return g.SignatureOK }
