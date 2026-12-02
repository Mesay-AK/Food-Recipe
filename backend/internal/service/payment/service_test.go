package payment

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"food-recipe/internal/domain"
	"food-recipe/internal/testutil"
)

var ctx = context.Background()

func setup(t *testing.T) (*Service, *testutil.MemDB, *testutil.FakeGateway) {
	t.Helper()
	db := testutil.NewMemDB()
	db.Users["buyer"] = domain.User{ID: "buyer", Name: "Buyer", Email: "buyer@x.co"}
	db.AddRecipe(1, "chef", "Doro Wat", "150")
	db.AddRecipe(2, "chef", "Free salad", "0")
	db.AddRecipe(3, "buyer", "Own recipe", "50.5")
	gw := &testutil.FakeGateway{}
	return NewService(db, gw, Config{ReturnURL: "https://x.test/done"}), db, gw
}

func paid(amount, curr string) domain.Transaction {
	return domain.Transaction{Status: domain.TransactionPaid, Amount: amount, Currency: curr}
}

func start(t *testing.T, svc *Service) string {
	t.Helper()
	started, err := svc.StartPurchase(ctx, "buyer", 1)
	if err != nil {
		t.Fatal(err)
	}
	if started.CheckoutURL != "https://chapa.test/pay/"+started.TxRef {
		t.Fatalf("checkout url %q does not belong to %q", started.CheckoutURL, started.TxRef)
	}
	return started.TxRef
}

func TestStartPurchase(t *testing.T) {
	svc, db, gw := setup(t)

	ref := start(t, svc)
	p := db.Purchases[ref]
	if p == nil || p.Status != domain.PurchasePending || p.Amount != "150.00" || p.UserID != "buyer" || p.RecipeID != 1 {
		t.Fatalf("pending purchase not recorded correctly: %+v", p)
	}
	if !strings.HasPrefix(ref, "bp-") || len(ref) < 20 {
		t.Fatalf("tx_ref should be random and unguessable: %q", ref)
	}
	sent := gw.Checkouts[0]
	if sent.Amount != "150.00" || sent.Currency != "ETB" || sent.Email != "buyer@x.co" || sent.ReturnURL != "https://x.test/done" || sent.TxRef != ref {
		t.Fatalf("checkout sent to gateway: %+v", sent)
	}

	if ref2 := start(t, svc); ref2 == ref {
		t.Fatal("tx_ref reused")
	}
}

func TestStartPurchaseRules(t *testing.T) {
	svc, db, _ := setup(t)
	cases := []struct {
		name     string
		recipeID int
		want     error
	}{
		{"free recipe", 2, domain.ErrNotForSale},
		{"own recipe", 3, domain.ErrOwnRecipe},
		{"missing recipe", 99, domain.ErrNotFound},
	}
	for _, c := range cases {
		if _, err := svc.StartPurchase(ctx, "buyer", c.recipeID); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v want %v", c.name, err, c.want)
		}
	}
	if len(db.Purchases) != 0 {
		t.Fatal("rejected purchases must not leave pending rows")
	}

	ref := start(t, svc)
	db.Purchases[ref].Status = domain.PurchaseSuccess
	if _, err := svc.StartPurchase(ctx, "buyer", 1); !errors.Is(err, domain.ErrAlreadyPurchased) {
		t.Fatalf("repurchase: %v", err)
	}
}

func TestFinalizeSuccessIsIdempotent(t *testing.T) {
	svc, _, gw := setup(t)
	ref := start(t, svc)
	gw.Tx = paid("150", "ETB") // "150" vs stored "150.00" must still match

	for i := 0; i < 3; i++ {
		if status, err := svc.Finalize(ctx, ref); err != nil || status != domain.PurchaseSuccess {
			t.Fatalf("call %d: %q %v", i, status, err)
		}
	}
	if gw.VerifyHits != 1 {
		t.Fatalf("finished purchases must not call the gateway again, hits=%d", gw.VerifyHits)
	}
}

func TestFinalizeRejectsWrongAmountOrCurrency(t *testing.T) {
	for name, tx := range map[string]domain.Transaction{
		"underpaid":      paid("1.00", "ETB"),
		"wrong currency": paid("150.00", "USD"),
		"garbage amount": paid("lots", "ETB"),
	} {
		t.Run(name, func(t *testing.T) {
			svc, db, gw := setup(t)
			ref := start(t, svc)
			gw.Tx = tx
			if _, err := svc.Finalize(ctx, ref); !errors.Is(err, domain.ErrAmountMismatch) {
				t.Fatalf("got %v", err)
			}
			if db.Purchases[ref].Status != domain.PurchasePending {
				t.Fatal("a mismatched payment must not be marked paid")
			}
		})
	}
}

func TestFinalizeStates(t *testing.T) {
	svc, db, gw := setup(t)

	ref := start(t, svc)
	gw.Tx = domain.Transaction{Status: domain.TransactionPending, Amount: "150", Currency: "ETB"}
	if s, err := svc.Finalize(ctx, ref); err != nil || s != domain.PurchasePending || db.Purchases[ref].Status != domain.PurchasePending {
		t.Fatalf("pending at gateway: %q %v", s, err)
	}

	gw.Tx = domain.Transaction{Status: domain.TransactionFailed, Amount: "150", Currency: "ETB"}
	if s, err := svc.Finalize(ctx, ref); err != nil || s != domain.PurchaseFailed || db.Purchases[ref].Status != domain.PurchaseFailed {
		t.Fatalf("failed: %q %v", s, err)
	}

	// The gateway failing (or not knowing the reference) is an error, never a success.
	ref2 := start(t, svc)
	gw.VerifyErr = errors.New("transaction not found")
	if _, err := svc.Finalize(ctx, ref2); err == nil || db.Purchases[ref2].Status != domain.PurchasePending {
		t.Fatalf("gateway error: %v", err)
	}

	if _, err := svc.Finalize(ctx, "bp-unknown"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown ref: %v", err)
	}
}

func TestVerifyForUserHidesOtherPeoplesPurchases(t *testing.T) {
	svc, db, gw := setup(t)
	ref := start(t, svc)
	gw.Tx = paid("150", "ETB")

	if _, err := svc.VerifyForUser(ctx, "someone-else", ref); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other user: %v", err)
	}
	if gw.VerifyHits != 0 || db.Purchases[ref].Status != domain.PurchasePending {
		t.Fatal("a non-owner must not trigger verification")
	}
	if s, err := svc.VerifyForUser(ctx, "buyer", ref); err != nil || s != domain.PurchaseSuccess {
		t.Fatalf("owner: %q %v", s, err)
	}
}

func TestVerifyWebhookDelegatesToGateway(t *testing.T) {
	svc, _, gw := setup(t)
	if svc.VerifyWebhook([]byte("x"), http.Header{}) {
		t.Fatal("rejected signature accepted")
	}
	gw.SignatureOK = true
	if !svc.VerifyWebhook([]byte("x"), http.Header{}) {
		t.Fatal("accepted signature rejected")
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
