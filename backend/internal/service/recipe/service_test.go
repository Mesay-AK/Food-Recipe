package recipe

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"food-recipe/internal/domain"
	"food-recipe/internal/testutil"
)

var ctx = context.Background()

var jpeg = append([]byte("\xff\xd8\xff\xe0"), bytes.Repeat([]byte{0}, 64)...)

func upload(b []byte) Upload { return Upload{Content: bytes.NewReader(b), Size: int64(len(b))} }

type zeros struct{}

func (zeros) Read(p []byte) (int, error) { clear(p); return len(p), nil }

// setup creates a service over the in-memory database with recipe 1 owned by "owner".
func setup() (*Service, *testutil.MemDB, *testutil.FakeObjects) {
	db, objs := testutil.NewMemDB(), testutil.NewFakeObjects()
	db.AddRecipe(1, "owner", "Doro Wat", "")
	return NewService(db, objs), db, objs
}

func TestAddImageStoresTheFileAndTheRow(t *testing.T) {
	svc, db, objs := setup()

	first, err := svc.AddImage(ctx, "owner", 1, upload(jpeg))
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.AddImage(ctx, "owner", 1, upload(jpeg))
	if err != nil {
		t.Fatal(err)
	}
	if !first.IsFeatured || second.IsFeatured {
		t.Fatalf("only the first photo is the cover: %+v %+v", first, second)
	}
	if first.RecipeID != 1 || !strings.HasPrefix(first.URL, "https://") || first.ID == second.ID {
		t.Fatalf("%+v", first)
	}
	if objs.Count() != 2 || len(db.Images) != 2 {
		t.Fatalf("objects=%d rows=%d", objs.Count(), len(db.Images))
	}
}

func TestAddImageOwnershipAndExistence(t *testing.T) {
	svc, db, objs := setup()
	if _, err := svc.AddImage(ctx, "mallory", 1, upload(jpeg)); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("non-owner: %v", err)
	}
	if _, err := svc.AddImage(ctx, "owner", 99, upload(jpeg)); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing recipe: %v", err)
	}
	if objs.Count() != 0 || len(db.Images) != 0 {
		t.Fatal("a refused upload must not store anything")
	}
}

func TestAddImageEnforcesThePhotoLimit(t *testing.T) {
	svc, _, objs := setup()
	for i := 0; i < MaxImagesPerRecipe; i++ {
		if _, err := svc.AddImage(ctx, "owner", 1, upload(jpeg)); err != nil {
			t.Fatalf("photo %d: %v", i+1, err)
		}
	}
	if _, err := svc.AddImage(ctx, "owner", 1, upload(jpeg)); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("the 11th photo: %v", err)
	}
	if objs.Count() != MaxImagesPerRecipe {
		t.Fatalf("a refused photo must not be uploaded: %d objects", objs.Count())
	}
}

func TestAddImageRejectsDisguisedAndOversizedImages(t *testing.T) {
	svc, db, objs := setup()

	html := upload([]byte("<html><script>alert(1)</script></html>"))
	if _, err := svc.AddImage(ctx, "owner", 1, html); !errors.Is(err, domain.ErrInvalidImage) {
		t.Fatalf("disguised html: %v", err)
	}
	// Declared size too large: rejected before reading anything.
	if _, err := svc.AddImage(ctx, "owner", 1, Upload{Content: bytes.NewReader(jpeg), Size: MaxImageBytes + 1}); !errors.Is(err, domain.ErrInvalidImage) {
		t.Fatalf("declared size: %v", err)
	}
	// A client that lies about the size is stopped by the stream limit.
	lying := Upload{Content: io.MultiReader(bytes.NewReader(jpeg), io.LimitReader(zeros{}, MaxImageBytes)), Size: 10}
	if _, err := svc.AddImage(ctx, "owner", 1, lying); !errors.Is(err, domain.ErrInvalidImage) {
		t.Fatalf("lying about size: %v", err)
	}
	if objs.Count() != 0 || len(db.Images) != 0 {
		t.Fatalf("rejected uploads left data behind: objects=%d rows=%d", objs.Count(), len(db.Images))
	}
}

func TestLimitedReaderAllowsExactlyTheLimit(t *testing.T) {
	ok := &limitedReader{r: io.LimitReader(zeros{}, 100), left: 100}
	if n, err := io.Copy(io.Discard, ok); err != nil || n != 100 {
		t.Fatalf("at the limit: %d %v", n, err)
	}
	over := &limitedReader{r: io.LimitReader(zeros{}, 101), left: 100}
	if _, err := io.Copy(io.Discard, over); !errors.Is(err, domain.ErrInvalidImage) {
		t.Fatalf("over the limit: %v", err)
	}
}

func TestAddImageRemovesTheFileWhenTheRowCannotBeSaved(t *testing.T) {
	svc, db, objs := setup()
	db.Failures["InsertRecipeImage"] = errors.New("hasura down")
	if _, err := svc.AddImage(ctx, "owner", 1, upload(jpeg)); err == nil {
		t.Fatal("expected failure")
	}
	if objs.Count() != 0 {
		t.Fatalf("orphaned file left behind: %d", objs.Count())
	}
}

func TestCleanupSurvivesACancelledRequest(t *testing.T) {
	svc, db, objs := setup()
	db.Failures["InsertRecipeImage"] = context.Canceled
	cctx, cancel := context.WithCancel(ctx)
	cancel() // the client went away mid-request
	if _, err := svc.AddImage(cctx, "owner", 1, upload(jpeg)); err == nil {
		t.Fatal("expected failure")
	}
	if objs.Count() != 0 {
		t.Fatalf("cleanup must still run after cancellation: %d", objs.Count())
	}
}

func TestDeleteImageOwnership(t *testing.T) {
	svc, db, objs := setup()
	a, _ := svc.AddImage(ctx, "owner", 1, upload(jpeg))
	_, _ = svc.AddImage(ctx, "owner", 1, upload(jpeg))

	if err := svc.DeleteImage(ctx, "mallory", 1, a.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("non-owner: %v", err)
	}
	if len(db.Images) != 2 || objs.Count() != 2 {
		t.Fatal("a rejected delete must not touch storage or the database")
	}
	if err := svc.DeleteImage(ctx, "owner", 1, 99999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing image: %v", err)
	}
	if err := svc.DeleteImage(ctx, "owner", 2, a.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("image under the wrong recipe: %v", err)
	}
	if err := svc.DeleteImage(ctx, "owner", 1, a.ID); err != nil {
		t.Fatal(err)
	}
	if len(db.Images) != 1 || objs.Count() != 1 {
		t.Fatal("owner delete should remove both the object and the row")
	}
}

func TestDeleteRecipe(t *testing.T) {
	svc, db, objs := setup()
	_, _ = svc.AddImage(ctx, "owner", 1, upload(jpeg))
	_, _ = svc.AddImage(ctx, "owner", 1, upload(jpeg))

	if err := svc.DeleteRecipe(ctx, "mallory", 1); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("non-owner: %v", err)
	}
	if err := svc.DeleteRecipe(ctx, "owner", 99); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if len(db.Recipes) != 1 || objs.Count() != 2 {
		t.Fatal("a refused delete must change nothing")
	}

	// Once someone has started buying it, it stays.
	_ = db.InsertPendingPurchase(ctx, domain.Purchase{UserID: "buyer", RecipeID: 1, TxRef: "r1"})
	if err := svc.DeleteRecipe(ctx, "owner", 1); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("bought recipe: %v", err)
	}
	delete(db.Purchases, "r1")

	if err := svc.DeleteRecipe(ctx, "owner", 1); err != nil {
		t.Fatal(err)
	}
	if len(db.Recipes) != 0 || len(db.Images) != 0 || objs.Count() != 0 {
		t.Fatalf("recipes=%d rows=%d files=%d", len(db.Recipes), len(db.Images), objs.Count())
	}
}
