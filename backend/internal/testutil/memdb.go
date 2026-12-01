// Package testutil holds in-memory fakes used by the end-to-end tests. Nothing in the
// production binary imports it.
package testutil

import (
	"context"
	"fmt"
	"sync"
	"time"

	"food-recipe/internal/database"
	"food-recipe/internal/models"
)

// MemDB is an in-memory implementation of every Store interface the services use
// (auth, payments, recipes), with the same semantics as the Hasura-backed client.
type MemDB struct {
	mu sync.Mutex

	Users     map[string]models.User
	Refresh   map[string]string // token hash -> user id
	Resets    map[string]ResetRow
	Recipes   map[int]database.Recipe
	Images    map[int]database.RecipeImageInfo
	Featured  map[int]int // recipe id -> featured image id
	Purchases map[string]*models.Purchase

	PingErr error // set to make /readyz fail
	nextID  int
}

type ResetRow struct {
	UserID  string
	Expires time.Time
}

func NewMemDB() *MemDB {
	return &MemDB{
		Users: map[string]models.User{}, Refresh: map[string]string{}, Resets: map[string]ResetRow{},
		Recipes: map[int]database.Recipe{}, Images: map[int]database.RecipeImageInfo{},
		Featured: map[int]int{}, Purchases: map[string]*models.Purchase{}, nextID: 100,
	}
}

func (m *MemDB) id() int { m.nextID++; return m.nextID }

// AddRecipe seeds a recipe (e.g. a priced one owned by another user).
func (m *MemDB) AddRecipe(id int, ownerID, title, price string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Recipes[id] = database.Recipe{ID: id, Title: title, OwnerID: ownerID, Price: price}
}

func (m *MemDB) Ping(context.Context) error { return m.PingErr }

// ---- users / sessions ----

func (m *MemDB) GetUserByEmail(_ context.Context, email string) (models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.Users {
		if u.Email == email {
			return u, nil
		}
	}
	return models.User{}, database.ErrUserNotFound
}

func (m *MemDB) GetUserByID(_ context.Context, id string) (models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u, ok := m.Users[id]; ok {
		return u, nil
	}
	return models.User{}, database.ErrUserNotFound
}

func (m *MemDB) InsertUser(_ context.Context, u models.User) (models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u.ID = fmt.Sprintf("user-%d", m.id())
	m.Users[u.ID] = u
	return u, nil
}

func (m *MemDB) StoreRefreshToken(_ context.Context, userID, hash string, _ time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Refresh[hash] = userID
	return nil
}

func (m *MemDB) RevokeAllRefreshTokens(_ context.Context, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for h, owner := range m.Refresh {
		if owner == userID {
			delete(m.Refresh, h)
		}
	}
	return nil
}

func (m *MemDB) DeleteRefreshToken(_ context.Context, hash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.Refresh, hash)
	return nil
}

func (m *MemDB) ConsumeRefreshToken(_ context.Context, hash string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	uid, ok := m.Refresh[hash]
	if !ok {
		return "", database.ErrInvalidRefreshToken
	}
	delete(m.Refresh, hash)
	return uid, nil
}

func (m *MemDB) StorePasswordResetRequest(_ context.Context, userID, hash string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Resets[hash] = ResetRow{userID, time.Now().Add(ttl)}
	return nil
}

func (m *MemDB) ConsumePasswordResetToken(_ context.Context, hash string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.Resets[hash]
	delete(m.Resets, hash)
	if !ok || time.Now().After(row.Expires) {
		return "", database.ErrInvalidResetToken
	}
	return row.UserID, nil
}

func (m *MemDB) UpdateUserPassword(_ context.Context, userID, hashed string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.Users[userID]
	if !ok {
		return database.ErrUserNotFound
	}
	u.Password = hashed
	m.Users[userID] = u
	return nil
}

// ---- recipes ----

func (m *MemDB) InsertRecipeWithImages(_ context.Context, userID, title, _ string, imgs []models.RecipeImage) (map[string]interface{}, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rid := m.id()
	m.Recipes[rid] = database.Recipe{ID: rid, Title: title, OwnerID: userID, Price: "0"}
	var out []map[string]interface{}
	for _, img := range imgs {
		iid := m.id()
		m.Images[iid] = database.RecipeImageInfo{ID: iid, RecipeID: rid, ImageURL: img.ImageURL, OwnerID: userID}
		if img.IsFeatured {
			m.Featured[rid] = iid
		}
		out = append(out, map[string]interface{}{"id": iid, "image_url": img.ImageURL, "is_featured": img.IsFeatured})
	}
	return map[string]interface{}{"insert_recipes_one": map[string]interface{}{"id": rid, "title": title, "recipe_images": out}}, nil
}

func (m *MemDB) GetRecipeImageWithOwner(_ context.Context, id int) (database.RecipeImageInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if i, ok := m.Images[id]; ok {
		return i, nil
	}
	return database.RecipeImageInfo{}, database.ErrNotFound
}

func (m *MemDB) GetRecipeOwner(ctx context.Context, id int) (string, error) {
	r, err := m.GetRecipe(ctx, id)
	return r.OwnerID, err
}

func (m *MemDB) GetRecipe(_ context.Context, id int) (database.Recipe, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.Recipes[id]; ok {
		return r, nil
	}
	return database.Recipe{}, database.ErrNotFound
}

func (m *MemDB) UpdateFeaturedImage(_ context.Context, recipeID, imageID int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if img, ok := m.Images[imageID]; !ok || img.RecipeID != recipeID {
		return database.ErrNotFound
	}
	m.Featured[recipeID] = imageID
	return nil
}

func (m *MemDB) DeleteRecipeImage(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.Images[id]; !ok {
		return database.ErrNotFound
	}
	delete(m.Images, id)
	return nil
}

// ---- purchases ----

func (m *MemDB) InsertPendingPurchase(_ context.Context, p models.Purchase) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p.Status = "pending"
	m.Purchases[p.TxRef] = &p
	return nil
}

func (m *MemDB) GetPurchaseByTxRef(_ context.Context, ref string) (models.Purchase, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.Purchases[ref]; ok {
		return *p, nil
	}
	return models.Purchase{}, database.ErrNotFound
}

func (m *MemDB) HasSuccessfulPurchase(_ context.Context, userID string, recipeID int) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.Purchases {
		if p.UserID == userID && p.RecipeID == int64(recipeID) && p.Status == "success" {
			return true, nil
		}
	}
	return false, nil
}

func (m *MemDB) SetPendingPurchaseStatus(_ context.Context, ref, status string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.Purchases[ref]; ok && p.Status == "pending" {
		p.Status = status
		return true, nil
	}
	return false, nil
}
