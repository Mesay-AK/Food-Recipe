// Package notification composes the transactional emails sent in response to events
// (new account, completed purchase). The transport layer only translates the incoming
// event into a call here.
package notification

import (
	"context"
	"fmt"
	"time"

	"food-recipe/internal/domain"
)

// Mailer delivers an email.
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

// Directory looks up who and what an event is about. Database events carry ids, not names
// or addresses.
type Directory interface {
	GetUserByID(ctx context.Context, id string) (domain.User, error)
	GetRecipe(ctx context.Context, recipeID int) (domain.Recipe, error)
}

type Service struct {
	mailer    Mailer
	directory Directory
}

func NewService(mailer Mailer, directory Directory) *Service {
	return &Service{mailer: mailer, directory: directory}
}

// Welcome greets a newly registered user.
func (s *Service) Welcome(ctx context.Context, name, email string) error {
	body := fmt.Sprintf("Hello %s,\n\nWelcome to Food Recipe! We're excited to have you.\n\nBest,\nThe Food Recipe Team", name)
	return s.mailer.Send(ctx, email, "Welcome to Food Recipe!", body)
}

// PurchaseChange describes a purchase row whose status was just updated.
type PurchaseChange struct {
	UserID   string
	RecipeID int
	From, To domain.PurchaseStatus
	At       time.Time
}

// PurchaseCompleted thanks the buyer, once: only the change INTO "success" sends an email, so
// a purchase that is updated again afterwards (or was never paid) does not email anyone. It
// reports whether an email was sent.
func (s *Service) PurchaseCompleted(ctx context.Context, c PurchaseChange) (sent bool, err error) {
	if c.To != domain.PurchaseSuccess || c.From == domain.PurchaseSuccess {
		return false, nil
	}
	user, err := s.directory.GetUserByID(ctx, c.UserID)
	if err != nil {
		return false, fmt.Errorf("finding the buyer: %w", err)
	}
	recipe, err := s.directory.GetRecipe(ctx, c.RecipeID)
	if err != nil {
		return false, fmt.Errorf("finding the recipe: %w", err)
	}
	date := c.At.Format("2 January 2006")
	body := fmt.Sprintf("Hello %s,\n\nThank you for purchasing '%s' on %s.\n\nEnjoy your meal!\n\nBest,\nThe Food Recipe Team", user.Name, recipe.Title, date)
	if err := s.mailer.Send(ctx, user.Email, "Your Recipe Purchase Confirmation", body); err != nil {
		return false, err
	}
	return true, nil
}
