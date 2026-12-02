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

func uploads(n int) []Upload {
	out := make([]Upload, n)
	for i := range out {
		out[i] = Upload{Content: bytes.NewReader(jpeg), Size: int64(len(jpeg))}
	}
	return out
}

func input(title string, n int) CreateInput {
	return CreateInput{OwnerID: "u1", Title: title, Description: "desc", Images: uploads(n)}
}

func setup() (*Service, *testutil.MemDB, *testutil.FakeObjects) {
	db, objs := testutil.NewMemDB(), testutil.NewFakeObjects()
	return NewService(db, objs), db, objs
}

func TestCreate(t *testing.T) {
	svc, db, objs := setup()

	out, err := svc.Create(ctx, input("  Doro Wat ", 3))
	if err != nil {
		t.Fatal(err)
	}
	if out.ID == 0 || out.Title != "Doro Wat" || len(out.Images) != 3 {
		t.Fatalf("recipe: %+v", out)
	}
	if !out.Images[0].IsFeatured || out.Images[1].IsFeatured || out.Images[2].IsFeatured {
		t.Fatalf("only the first image should be featured: %+v", out.Images)
	}
	if objs.Count() != 3 || len(db.Images) != 3 {
		t.Fatalf("objects=%d rows=%d", objs.Count(), len(db.Images))
	}
}

func TestCreateValidation(t *testing.T) {
	svc, _, _ := setup()
	cases := map[string]CreateInput{
		"blank title":    {OwnerID: "u1", Title: "   ", Images: uploads(1)},
		"long title":     {OwnerID: "u1", Title: strings.Repeat("x", 151), Images: uploads(1)},
		"long desc":      {OwnerID: "u1", Title: "t", Description: strings.Repeat("x", 5001), Images: uploads(1)},
		"no images":      {OwnerID: "u1", Title: "t"},
		"too many files": {OwnerID: "u1", Title: "t", Images: uploads(MaxImagesPerRecipe + 1)},
	}
	for name, in := range cases {
		if _, err := svc.Create(ctx, in); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCreateRejectsDisguisedAndOversizedImages(t *testing.T) {
	svc, db, objs := setup()

	html := Upload{Content: strings.NewReader("<html><script>alert(1)</script></html>"), Size: 40}
	in := CreateInput{OwnerID: "u1", Title: "t", Images: []Upload{{Content: bytes.NewReader(jpeg)}, html}}
	if _, err := svc.Create(ctx, in); !errors.Is(err, domain.ErrInvalidImage) {
		t.Fatalf("disguised html: %v", err)
	}

	// Declared size too large: rejected before reading anything.
	in = CreateInput{OwnerID: "u1", Title: "t", Images: []Upload{{Content: bytes.NewReader(jpeg), Size: MaxImageBytes + 1}}}
	if _, err := svc.Create(ctx, in); !errors.Is(err, domain.ErrInvalidImage) {
		t.Fatalf("declared size: %v", err)
	}

	// A client that lies about the size is stopped by the stream limit.
	big := io.MultiReader(bytes.NewReader(jpeg), io.LimitReader(zeros{}, MaxImageBytes))
	in = CreateInput{OwnerID: "u1", Title: "t", Images: []Upload{{Content: big, Size: 10}}}
	if _, err := svc.Create(ctx, in); !errors.Is(err, domain.ErrInvalidImage) {
		t.Fatalf("lying about size: %v", err)
	}

	if objs.Count() != 0 || len(db.Recipes) != 0 {
		t.Fatalf("failed uploads left data behind: objects=%d recipes=%d", objs.Count(), len(db.Recipes))
	}
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) { clear(p); return len(p), nil }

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

func TestCreateCleansUpOnUploadFailure(t *testing.T) {
	svc, _, objs := setup()
	objs.FailPutOn = 3

	if _, err := svc.Create(ctx, input("t", 4)); err == nil {
		t.Fatal("expected failure")
	}
	if objs.Count() != 0 {
		t.Fatalf("orphaned objects left behind: %d", objs.Count())
	}
}

func TestCreateCleansUpOnDatabaseFailure(t *testing.T) {
	svc, db, objs := setup()
	db.Failures["InsertRecipeWithImages"] = errors.New("hasura down")

	if _, err := svc.Create(ctx, input("t", 2)); err == nil {
		t.Fatal("expected failure")
	}
	if objs.Count() != 0 {
		t.Fatalf("orphaned objects left behind: %d", objs.Count())
	}
}

func TestCleanupSurvivesCancelledRequest(t *testing.T) {
	svc, db, objs := setup()
	db.Failures["InsertRecipeWithImages"] = context.Canceled
	cctx, cancel := context.WithCancel(ctx)

	// The upload succeeds, then the client goes away before the database write.
	in := input("t", 2)
	cancel()
	if _, err := svc.Create(cctx, in); err == nil {
		t.Fatal("expected failure")
	}
	if objs.Count() != 0 {
		t.Fatalf("cleanup must still run after cancellation: %d", objs.Count())
	}
}

// seeded creates u1's recipe with two images and returns their ids.
func seeded(t *testing.T, svc *Service) (recipeID, img1, img2 int) {
	t.Helper()
	r, err := svc.Create(ctx, input("Doro", 2))
	if err != nil {
		t.Fatal(err)
	}
	return r.ID, r.Images[0].ID, r.Images[1].ID
}

func TestDeleteImageOwnership(t *testing.T) {
	svc, db, objs := setup()
	recipeID, img, _ := seeded(t, svc)

	if err := svc.DeleteImage(ctx, "mallory", recipeID, img); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("non-owner: %v", err)
	}
	if len(db.Images) != 2 || objs.Count() != 2 {
		t.Fatal("a rejected delete must not touch storage or the database")
	}
	if err := svc.DeleteImage(ctx, "u1", recipeID, 99999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing image: %v", err)
	}
	if err := svc.DeleteImage(ctx, "u1", recipeID+1, img); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("image under the wrong recipe: %v", err)
	}
	if err := svc.DeleteImage(ctx, "u1", recipeID, img); err != nil {
		t.Fatal(err)
	}
	if len(db.Images) != 1 || objs.Count() != 1 {
		t.Fatal("owner delete should remove both the object and the row")
	}
}

func TestSetFeatured(t *testing.T) {
	svc, db, _ := setup()
	recipeID, img1, img2 := seeded(t, svc)
	db.AddRecipe(900, "u2", "Other", "0")
	db.Images[901] = domain.RecipeImage{ID: 901, RecipeID: 900}

	if err := svc.SetFeatured(ctx, "mallory", recipeID, img2); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("non-owner: %v", err)
	}
	// An image from someone else's recipe can't be attached to my recipe.
	if err := svc.SetFeatured(ctx, "u1", recipeID, 901); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign image: %v", err)
	}
	if db.FeaturedImage(recipeID) != img1 {
		t.Fatal("rejected requests must not write")
	}
	if err := svc.SetFeatured(ctx, "u1", recipeID, img2); err != nil || db.FeaturedImage(recipeID) != img2 {
		t.Fatalf("owner: %v featured=%d", err, db.FeaturedImage(recipeID))
	}
}
