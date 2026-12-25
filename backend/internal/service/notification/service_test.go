package notification

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"food-recipe/internal/domain"
	"food-recipe/internal/testutil"
)

var ctx = context.Background()

func setup() (*Service, *testutil.FakeMailer, *testutil.MemDB) {
	db := testutil.NewMemDB()
	db.Users["u1"] = domain.User{ID: "u1", Name: "Abebe", Email: "abebe@x.co"}
	db.AddRecipe(5, "chef", "Doro Wat", "150")
	m := &testutil.FakeMailer{}
	return NewService(m, db), m, db
}

func TestWelcome(t *testing.T) {
	s, m, _ := setup()
	if err := s.Welcome(ctx, "Newbie", "new@x.co"); err != nil {
		t.Fatal(err)
	}
	msgs := m.Messages()
	if len(msgs) != 1 || msgs[0].To != "new@x.co" || !strings.Contains(msgs[0].Body, "Newbie") {
		t.Fatalf("%+v", msgs)
	}
}

func change(from, to domain.PurchaseStatus) PurchaseChange {
	return PurchaseChange{UserID: "u1", RecipeID: 5, From: from, To: to, At: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)}
}

func TestPurchaseCompletedEmailsTheBuyerOnceAndOnlyOnSuccess(t *testing.T) {
	s, m, _ := setup()

	for _, c := range []PurchaseChange{
		change(domain.PurchasePending, domain.PurchaseFailed),
		change(domain.PurchasePending, domain.PurchasePending),
		change(domain.PurchaseSuccess, domain.PurchaseSuccess), // updated again after being paid
	} {
		if sent, err := s.PurchaseCompleted(ctx, c); err != nil || sent {
			t.Fatalf("%s -> %s: sent=%v err=%v", c.From, c.To, sent, err)
		}
	}
	if len(m.Messages()) != 0 {
		t.Fatal("nothing should have been sent yet")
	}

	sent, err := s.PurchaseCompleted(ctx, change(domain.PurchasePending, domain.PurchaseSuccess))
	if err != nil || !sent {
		t.Fatalf("sent=%v err=%v", sent, err)
	}
	got := m.Messages()
	if len(got) != 1 || got[0].To != "abebe@x.co" || !strings.Contains(got[0].Body, "Doro Wat") || !strings.Contains(got[0].Body, "2 January 2026") || !strings.Contains(got[0].Body, "Abebe") {
		t.Fatalf("%+v", got)
	}
}

func TestPurchaseCompletedSurfacesFailuresSoTheEventIsRetried(t *testing.T) {
	s, m, db := setup()
	m.SendErr = errors.New("smtp down")
	if _, err := s.PurchaseCompleted(ctx, change(domain.PurchasePending, domain.PurchaseSuccess)); err == nil {
		t.Fatal("a delivery failure must surface")
	}
	m.SendErr = nil

	c := change(domain.PurchasePending, domain.PurchaseSuccess)
	c.UserID = "ghost"
	if _, err := s.PurchaseCompleted(ctx, c); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("unknown buyer: %v", err)
	}
	c = change(domain.PurchasePending, domain.PurchaseSuccess)
	c.RecipeID = 999
	if _, err := s.PurchaseCompleted(ctx, c); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown recipe: %v", err)
	}
	_ = db
}
