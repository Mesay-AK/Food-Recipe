package recipes

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"food-recipe/internal/database"
	"food-recipe/internal/models"
)

var ctx = context.Background()

type fakeStore struct {
	insertErr error
	inserted  []models.RecipeImage
	images    map[int]database.RecipeImageInfo
	owners    map[int]string
	deleted   []int
	featured  [2]int
}

func (f *fakeStore) InsertRecipeWithImages(_ context.Context, userID, title, _ string, imgs []models.RecipeImage) (map[string]interface{}, error) {
	if f.insertErr != nil {
		return nil, f.insertErr
	}
	f.inserted = imgs
	return map[string]interface{}{"insert_recipes_one": map[string]interface{}{"title": title}}, nil
}
func (f *fakeStore) GetRecipeImageWithOwner(_ context.Context, id int) (database.RecipeImageInfo, error) {
	if i, ok := f.images[id]; ok {
		return i, nil
	}
	return database.RecipeImageInfo{}, database.ErrNotFound
}
func (f *fakeStore) GetRecipeOwner(_ context.Context, id int) (string, error) {
	if o, ok := f.owners[id]; ok {
		return o, nil
	}
	return "", database.ErrNotFound
}
func (f *fakeStore) UpdateFeaturedImage(_ context.Context, r, i int) error {
	f.featured = [2]int{r, i}
	return nil
}
func (f *fakeStore) DeleteRecipeImage(_ context.Context, id int) error {
	f.deleted = append(f.deleted, id)
	return nil
}

type fakeObjects struct {
	failOnUpload int // 1-based index of the upload that fails; 0 = never
	uploads      int
	live         map[string]bool // object path -> exists
}

func newObjects() *fakeObjects { return &fakeObjects{live: map[string]bool{}} }

func (o *fakeObjects) Upload(_ context.Context, f io.Reader, _ int64, userID string) (string, error) {
	o.uploads++
	if o.uploads == o.failOnUpload {
		return "", errors.New("storage unavailable")
	}
	io.Copy(io.Discard, f)
	path := fmt.Sprintf("recipes/%s/%d.jpg", userID, o.uploads)
	o.live[path] = true
	return "https://storage.googleapis.com/bkt/" + path, nil
}
func (o *fakeObjects) Delete(_ context.Context, p string) error { delete(o.live, p); return nil }
func (o *fakeObjects) ObjectPath(u string) (string, error) {
	p, ok := strings.CutPrefix(u, "https://storage.googleapis.com/bkt/")
	if !ok {
		return "", errors.New("foreign url")
	}
	return p, nil
}

// files builds real multipart.FileHeaders by parsing a generated form.
func files(t *testing.T, n int) []*multipart.FileHeader {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for i := 0; i < n; i++ {
		fw, _ := w.CreateFormFile("images", fmt.Sprintf("f%d.jpg", i))
		fw.Write([]byte("fake image bytes"))
	}
	w.Close()
	req := httptest.NewRequest(http.MethodPost, "/", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	if err := req.ParseMultipartForm(1 << 20); err != nil {
		t.Fatal(err)
	}
	return req.MultipartForm.File["images"]
}

func TestCreate(t *testing.T) {
	store, objs := &fakeStore{}, newObjects()
	svc := NewService(store, objs)

	out, err := svc.Create(ctx, "u1", "  Doro Wat ", "desc", files(t, 3))
	if err != nil || out == nil {
		t.Fatal(err)
	}
	if len(store.inserted) != 3 || !store.inserted[0].IsFeatured || store.inserted[1].IsFeatured || store.inserted[2].IsFeatured {
		t.Fatalf("only the first image should be featured: %+v", store.inserted)
	}
	if len(objs.live) != 3 {
		t.Fatalf("objects: %v", objs.live)
	}
}

func TestCreateValidation(t *testing.T) {
	svc := NewService(&fakeStore{}, newObjects())
	cases := map[string]struct {
		title, desc string
		n           int
	}{
		"blank title":    {"   ", "d", 1},
		"long title":     {strings.Repeat("x", 151), "d", 1},
		"long desc":      {"t", strings.Repeat("x", 5001), 1},
		"no images":      {"t", "d", 0},
		"too many files": {"t", "d", MaxImagesPerRecipe + 1},
	}
	for name, c := range cases {
		var fs []*multipart.FileHeader
		if c.n > 0 {
			fs = files(t, c.n)
		}
		if _, err := svc.Create(ctx, "u1", c.title, c.desc, fs); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCreateCleansUpOnUploadFailure(t *testing.T) {
	objs := newObjects()
	objs.failOnUpload = 3
	svc := NewService(&fakeStore{}, objs)

	if _, err := svc.Create(ctx, "u1", "t", "d", files(t, 4)); err == nil {
		t.Fatal("expected failure")
	}
	if len(objs.live) != 0 {
		t.Fatalf("orphaned objects left behind: %v", objs.live)
	}
}

func TestCreateCleansUpOnDatabaseFailure(t *testing.T) {
	objs := newObjects()
	svc := NewService(&fakeStore{insertErr: errors.New("hasura down")}, objs)

	if _, err := svc.Create(ctx, "u1", "t", "d", files(t, 2)); err == nil {
		t.Fatal("expected failure")
	}
	if len(objs.live) != 0 {
		t.Fatalf("orphaned objects left behind: %v", objs.live)
	}
}

func TestCleanupSurvivesCancelledRequest(t *testing.T) {
	objs := newObjects()
	cctx, cancel := context.WithCancel(ctx)
	store := &fakeStore{}
	store.insertErr = context.Canceled
	svc := NewService(store, objs)

	cancel() // client went away mid-request
	if _, err := svc.Create(cctx, "u1", "t", "d", files(t, 2)); err == nil {
		t.Fatal("expected failure")
	}
	if len(objs.live) != 0 {
		t.Fatalf("cleanup must still run after cancellation: %v", objs.live)
	}
}

func TestDeleteImageOwnership(t *testing.T) {
	objs := newObjects()
	objs.live["recipes/u1/1.jpg"] = true
	store := &fakeStore{images: map[int]database.RecipeImageInfo{
		5: {ID: 5, RecipeID: 1, ImageURL: "https://storage.googleapis.com/bkt/recipes/u1/1.jpg", OwnerID: "u1"},
	}}
	svc := NewService(store, objs)

	if err := svc.DeleteImage(ctx, "mallory", 5); !errors.Is(err, ErrForbidden) {
		t.Fatalf("non-owner: %v", err)
	}
	if len(store.deleted) != 0 || !objs.live["recipes/u1/1.jpg"] {
		t.Fatal("a rejected delete must not touch storage or the database")
	}
	if err := svc.DeleteImage(ctx, "u1", 999); !errors.Is(err, database.ErrNotFound) {
		t.Fatalf("missing image: %v", err)
	}
	if err := svc.DeleteImage(ctx, "u1", 5); err != nil {
		t.Fatal(err)
	}
	if len(store.deleted) != 1 || objs.live["recipes/u1/1.jpg"] {
		t.Fatal("owner delete should remove both the object and the row")
	}
}

func TestSetFeatured(t *testing.T) {
	store := &fakeStore{
		owners: map[int]string{1: "u1", 2: "u2"},
		images: map[int]database.RecipeImageInfo{10: {ID: 10, RecipeID: 1}, 20: {ID: 20, RecipeID: 2}},
	}
	svc := NewService(store, newObjects())

	if err := svc.SetFeatured(ctx, "mallory", 1, 10); !errors.Is(err, ErrForbidden) {
		t.Fatalf("non-owner: %v", err)
	}
	// An image from someone else's recipe can't be attached to my recipe.
	if err := svc.SetFeatured(ctx, "u1", 1, 20); !errors.Is(err, database.ErrNotFound) {
		t.Fatalf("foreign image: %v", err)
	}
	if store.featured != [2]int{} {
		t.Fatal("rejected requests must not write")
	}
	if err := svc.SetFeatured(ctx, "u1", 1, 10); err != nil || store.featured != [2]int{1, 10} {
		t.Fatalf("owner: %v %v", err, store.featured)
	}
}
