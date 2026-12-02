// Package notification composes the transactional emails sent in response to events
// (new account, completed purchase). The transport layer only translates the incoming
// event into a call here.
package notification

import (
	"context"
	"fmt"

	"food-recipe/internal/domain"
)

// Mailer delivers an email.
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

type Service struct {
	mailer Mailer
}

func NewService(mailer Mailer) *Service { return &Service{mailer: mailer} }

// Welcome greets a newly registered user.
func (s *Service) Welcome(ctx context.Context, name, email string) error {
	body := fmt.Sprintf("Hello %s,\n\nWelcome to Food Recipe! We're excited to have you.\n\nBest,\nThe Food Recipe Team", name)
	return s.mailer.Send(ctx, email, "Welcome to Food Recipe!", body)
}

// PurchaseReceipt describes a purchase row as reported by the event source.
type PurchaseReceipt struct {
	Email      string
	Status     domain.PurchaseStatus
	RecipeName string
	Date       string
}

// PurchaseConfirmed thanks the buyer. It reports whether an email was sent: purchases
// that are not completed (e.g. still pending) must not trigger a "thank you".
func (s *Service) PurchaseConfirmed(ctx context.Context, p PurchaseReceipt) (sent bool, err error) {
	if p.Status != "" && p.Status != domain.PurchaseSuccess {
		return false, nil
	}
	body := fmt.Sprintf("Hello,\n\nThank you for purchasing '%s' on %s.\n\nEnjoy your meal!\n\nBest,\nThe Food Recipe Team", p.RecipeName, p.Date)
	if err := s.mailer.Send(ctx, p.Email, "Your Recipe Purchase Confirmation", body); err != nil {
		return false, err
	}
	return true, nil
}
