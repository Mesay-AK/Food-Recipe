package notification

import (
	"context"
	"errors"
	"strings"
	"testing"

	"food-recipe/internal/domain"
	"food-recipe/internal/testutil"
)

var ctx = context.Background()

func TestWelcome(t *testing.T) {
	m := &testutil.FakeMailer{}
	if err := NewService(m).Welcome(ctx, "Newbie", "new@x.co"); err != nil {
		t.Fatal(err)
	}
	msgs := m.Messages()
	if len(msgs) != 1 || msgs[0].To != "new@x.co" || !strings.Contains(msgs[0].Body, "Newbie") {
		t.Fatalf("%+v", msgs)
	}
}

func TestPurchaseConfirmedOnlySendsForCompletedPurchases(t *testing.T) {
	m := &testutil.FakeMailer{}
	svc := NewService(m)
	receipt := func(s domain.PurchaseStatus) PurchaseReceipt {
		return PurchaseReceipt{Email: "b@x.co", Status: s, RecipeName: "Doro Wat", Date: "2026-01-01"}
	}

	for _, s := range []domain.PurchaseStatus{domain.PurchasePending, domain.PurchaseFailed} {
		if sent, err := svc.PurchaseConfirmed(ctx, receipt(s)); err != nil || sent {
			t.Fatalf("%s: sent=%v err=%v", s, sent, err)
		}
	}
	if len(m.Messages()) != 0 {
		t.Fatal("no email for unfinished purchases")
	}

	for _, s := range []domain.PurchaseStatus{domain.PurchaseSuccess, ""} {
		if sent, err := svc.PurchaseConfirmed(ctx, receipt(s)); err != nil || !sent {
			t.Fatalf("%q: sent=%v err=%v", s, sent, err)
		}
	}
	if got := m.Messages(); len(got) != 2 || !strings.Contains(got[0].Body, "Doro Wat") {
		t.Fatalf("%+v", got)
	}

	m.SendErr = errors.New("smtp down")
	if _, err := svc.PurchaseConfirmed(ctx, receipt(domain.PurchaseSuccess)); err == nil {
		t.Fatal("delivery failure must surface so the event is retried")
	}
}
