// Package testutil holds the in-memory fakes shared by the service and end-to-end tests:
// one database implementing every repository port, plus fake mail, object storage and
// payment gateway. Nothing in the production binary imports it.
package testutil

import (
	"context"
	"fmt"
	"sync"
	"time"

	"food-recipe/internal/domain"
)

// MemDB is an in-memory implementation of every repository interface the services use
// (auth, payment, recipe, ...), with the same semantics as the Hasura adapter. Tests
// may read and seed the exported maps directly while no request is in flight.
type MemDB struct {
	mu sync.Mutex

	Users   map[string]domain.User
	Refresh map[string]string // token hash -> user id
	// RefreshExpiry records when each refresh token expires.
	RefreshExpiry map[string]time.Time
	Resets        map[string]ResetRow
	Recipes       map[int]domain.Recipe
	Images        map[int]domain.RecipeImage
	Purchases     map[string]*domain.Purchase // by tx_ref

	// Failures injects an error into the named method (e.g. "GetUserByEmail").
	Failures map[string]error
	PingErr  error // set to make readiness checks fail

	nextID int
}

type ResetRow struct {
	UserID  string
	Expires time.Time
}

func NewMemDB() *MemDB {
	return &MemDB{
		Users: map[string]domain.User{}, Refresh: map[string]string{}, RefreshExpiry: map[string]time.Time{}, Resets: map[string]ResetRow{},
		Recipes: map[int]domain.Recipe{}, Images: map[int]domain.RecipeImage{},
		Purchases: map[string]*domain.Purchase{}, Failures: map[string]error{}, nextID: 100,
	}
}

func (m *MemDB) id() int { m.nextID++; return m.nextID }

func (m *MemDB) failure(method string) error { return m.Failures[method] }

// AddUser seeds a user and returns it with its generated id.
func (m *MemDB) AddUser(name, email string) domain.User {
	m.mu.Lock()
	defer m.mu.Unlock()
	u := domain.User{ID: fmt.Sprintf("user-%d", m.id()), Name: name, Email: email, Role: domain.RoleUser}
	m.Users[u.ID] = u
	return u
}

// AddRecipe seeds a recipe (e.g. a priced one owned by another user).
func (m *MemDB) AddRecipe(id int, ownerID, title, price string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Recipes[id] = domain.Recipe{ID: id, Title: title, OwnerID: ownerID, Price: price}
}

// FeaturedImage returns the id of the recipe's featured image, or 0.
func (m *MemDB) FeaturedImage(recipeID int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, img := range m.Images {
		if img.RecipeID == recipeID && img.IsFeatured {
			return id
		}
	}
	return 0
}

func (m *MemDB) Ping(context.Context) error { return m.PingErr }

// ---- users / sessions ----

func (m *MemDB) GetUserByEmail(_ context.Context, email string) (domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.failure("GetUserByEmail"); err != nil {
		return domain.User{}, err
	}
	for _, u := range m.Users {
		if u.Email == email {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (m *MemDB) GetUserByID(_ context.Context, id string) (domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u, ok := m.Users[id]; ok {
		return u, nil
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (m *MemDB) InsertUser(_ context.Context, u domain.User) (domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u.ID = fmt.Sprintf("user-%d", m.id())
	m.Users[u.ID] = u
	return u, nil
}

func (m *MemDB) StoreRefreshToken(_ context.Context, userID, hash string, expiresAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Refresh[hash] = userID
	m.RefreshExpiry[hash] = expiresAt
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
		return "", domain.ErrInvalidRefreshToken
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
		return "", domain.ErrInvalidResetToken
	}
	return row.UserID, nil
}

func (m *MemDB) UpdateUserPassword(_ context.Context, userID, hash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.Users[userID]
	if !ok {
		return domain.ErrUserNotFound
	}
	u.PasswordHash = hash
	m.Users[userID] = u
	return nil
}

// ---- recipes ----

func (m *MemDB) InsertRecipeWithImages(_ context.Context, r domain.Recipe) (domain.Recipe, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.failure("InsertRecipeWithImages"); err != nil {
		return domain.Recipe{}, err
	}
	r.ID = m.id()
	if r.Price == "" {
		r.Price = "0"
	}
	imgs := make([]domain.RecipeImage, len(r.Images))
	for i, img := range r.Images {
		img.ID, img.RecipeID = m.id(), r.ID
		m.Images[img.ID] = img
		imgs[i] = img
	}
	r.Images = imgs
	stored := r
	stored.Images = nil
	m.Recipes[r.ID] = stored
	return r, nil
}

func (m *MemDB) GetRecipeImageWithOwner(_ context.Context, id int) (domain.RecipeImage, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	img, ok := m.Images[id]
	if !ok {
		return domain.RecipeImage{}, "", domain.ErrNotFound
	}
	return img, m.Recipes[img.RecipeID].OwnerID, nil
}

func (m *MemDB) GetRecipe(_ context.Context, id int) (domain.Recipe, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.Recipes[id]; ok {
		return r, nil
	}
	return domain.Recipe{}, domain.ErrNotFound
}

func (m *MemDB) UpdateFeaturedImage(_ context.Context, recipeID, imageID int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if img, ok := m.Images[imageID]; !ok || img.RecipeID != recipeID {
		return domain.ErrNotFound
	}
	for id, img := range m.Images {
		if img.RecipeID == recipeID {
			img.IsFeatured = id == imageID
			m.Images[id] = img
		}
	}
	return nil
}

func (m *MemDB) DeleteRecipeImage(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.Images[id]; !ok {
		return domain.ErrNotFound
	}
	delete(m.Images, id)
	return nil
}

// ---- purchases ----

func (m *MemDB) InsertPendingPurchase(_ context.Context, p domain.Purchase) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p.Status = domain.PurchasePending
	m.Purchases[p.TxRef] = &p
	return nil
}

func (m *MemDB) GetPurchaseByTxRef(_ context.Context, ref string) (domain.Purchase, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.Purchases[ref]; ok {
		return *p, nil
	}
	return domain.Purchase{}, domain.ErrNotFound
}

func (m *MemDB) HasSuccessfulPurchase(_ context.Context, userID string, recipeID int) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.Purchases {
		if p.UserID == userID && p.RecipeID == recipeID && p.Status == domain.PurchaseSuccess {
			return true, nil
		}
	}
	return false, nil
}

func (m *MemDB) SetPendingPurchaseStatus(_ context.Context, ref string, status domain.PurchaseStatus) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.Purchases[ref]; ok && p.Status == domain.PurchasePending {
		p.Status = status
		return true, nil
	}
	return false, nil
}

// ---- photos and housekeeping ----

func (m *MemDB) InsertRecipeImage(_ context.Context, recipeID int, imageURL string, featured bool) (domain.RecipeImage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.failure("InsertRecipeImage"); err != nil {
		return domain.RecipeImage{}, err
	}
	if _, ok := m.Recipes[recipeID]; !ok {
		return domain.RecipeImage{}, domain.ErrNotFound
	}
	img := domain.RecipeImage{ID: m.id(), RecipeID: recipeID, URL: imageURL, IsFeatured: featured}
	m.Images[img.ID] = img
	return img, nil
}

func (m *MemDB) CountRecipeImages(_ context.Context, recipeID int) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, img := range m.Images {
		if img.RecipeID == recipeID {
			n++
		}
	}
	return n, nil
}

func (m *MemDB) DeleteExpiredTokens(_ context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for hash, row := range m.Resets {
		if time.Now().After(row.Expires) {
			delete(m.Resets, hash)
			n++
		}
	}
	for hash := range m.RefreshExpiry {
		if time.Now().After(m.RefreshExpiry[hash]) {
			delete(m.RefreshExpiry, hash)
			if _, live := m.Refresh[hash]; live {
				delete(m.Refresh, hash)
				n++
			}
		}
	}
	return n, nil
}
