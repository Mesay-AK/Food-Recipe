//go:build integration

package hasura_test

// Integration tests against a RUNNING Hasura built from ../../hasura (migrations + metadata).
//
//	docker compose up -d postgres hasura
//	HASURA_TEST_ENDPOINT=http://localhost:8080/v1/graphql \
//	HASURA_TEST_ADMIN_SECRET=... HASURA_TEST_JWT_SECRET=... \
//	  go test -tags integration -count=1 ./internal/infrastructure/hasura/
//
// Part 1 runs the production adapter against the real schema (the unit tests only check
// the shape of what it sends). Part 2 uses real JWTs from our token manager to check the
// Hasura permissions that keep premium content, purchases and other people's data safe.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"food-recipe/internal/domain"
	"food-recipe/internal/infrastructure/hasura"
	"food-recipe/internal/infrastructure/jwt"
	"food-recipe/internal/pkg/secret"
)

var (
	endpoint  = os.Getenv("HASURA_TEST_ENDPOINT")
	adminKey  = os.Getenv("HASURA_TEST_ADMIN_SECRET")
	jwtSecret = os.Getenv("HASURA_TEST_JWT_SECRET")
	bg        = context.Background()
)

func setup(t *testing.T) (*hasura.Client, *jwt.Manager) {
	t.Helper()
	if endpoint == "" || adminKey == "" || jwtSecret == "" {
		t.Skip("set HASURA_TEST_ENDPOINT, HASURA_TEST_ADMIN_SECRET and HASURA_TEST_JWT_SECRET")
	}
	tokens, err := jwt.NewManager(jwtSecret, strings.Repeat("r", 32))
	if err != nil {
		t.Fatal(err)
	}
	return hasura.New(endpoint, adminKey), tokens
}

// ---- raw GraphQL as a given identity ----

type gqlResult struct {
	Data   map[string]json.RawMessage
	Errors []struct{ Message string }
}

// gql sends a query as `token` ("" = anonymous, "admin" = admin secret).
func gql(t *testing.T, token, query string, vars map[string]any) gqlResult {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"query": query, "variables": vars})
	req, _ := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	switch token {
	case "":
	case "admin":
		req.Header.Set("x-hasura-admin-secret", adminKey)
	default:
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out gqlResult
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

func (r gqlResult) ok(t *testing.T) gqlResult {
	t.Helper()
	if len(r.Errors) > 0 {
		t.Fatalf("unexpected GraphQL error: %s", r.Errors[0].Message)
	}
	return r
}

func (r gqlResult) denied(t *testing.T, what string) {
	t.Helper()
	if len(r.Errors) == 0 {
		t.Fatalf("%s: expected the request to be refused, but it succeeded: %v", what, r.Data)
	}
}

func (r gqlResult) rows(t *testing.T, field string) int {
	t.Helper()
	var list []json.RawMessage
	if err := json.Unmarshal(r.Data[field], &list); err != nil {
		t.Fatalf("%s: %v (%s)", field, err, r.Data[field])
	}
	return len(list)
}

func (r gqlResult) affected(t *testing.T, field string) int {
	t.Helper()
	var v struct {
		AffectedRows int `json:"affected_rows"`
	}
	if err := json.Unmarshal(r.Data[field], &v); err != nil {
		t.Fatalf("%s: %v", field, err)
	}
	return v.AffectedRows
}

// ---- fixtures ----

type person struct {
	user  domain.User
	token string
}

func newPerson(t *testing.T, db *hasura.Client, tokens *jwt.Manager, name string) person {
	t.Helper()
	suffix, _ := secret.RandomHex(4)
	u, err := db.InsertUser(bg, domain.User{Name: name, Email: strings.ToLower(name) + "-" + suffix + "@test.co", PasswordHash: "$2a$04$hash", Role: domain.RoleUser})
	if err != nil {
		t.Fatal(err)
	}
	tok, err := tokens.NewAccess(u)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// Purchases are protected by ON DELETE RESTRICT, so remove them first.
		gql(t, "admin", `mutation($u: uuid!) { delete_purchases(where:{user_id:{_eq:$u}}){affected_rows} delete_recipes(where:{user_id:{_eq:$u}}){affected_rows} delete_users(where:{id:{_eq:$u}}){affected_rows} }`, map[string]any{"u": u.ID})
	})
	return person{user: u, token: tok}
}

func newRecipe(t *testing.T, db *hasura.Client, owner person, title, price string) domain.Recipe {
	t.Helper()
	r, err := db.InsertRecipeWithImages(bg, domain.Recipe{OwnerID: owner.user.ID, Title: title, Description: "d", Images: []domain.RecipeImage{
		{URL: "https://res.cloudinary.com/demo/image/upload/v1/a.jpg", IsFeatured: true},
		{URL: "https://res.cloudinary.com/demo/image/upload/v1/b.jpg"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if price != "" {
		gql(t, "admin", `mutation($id:Int!,$p:numeric){update_recipes_by_pk(pk_columns:{id:$id},_set:{price:$p}){id}}`, map[string]any{"id": r.ID, "p": price}).ok(t)
	}
	gql(t, "admin", `mutation($id:Int!){
		a: insert_recipe_steps_one(object:{recipe_id:$id,position:1,instruction:"Secret step"}){id}
		b: insert_recipe_ingredients_one(object:{recipe_id:$id,position:1,name:"Secret ingredient",quantity:2,unit:"cups"}){id}}`, map[string]any{"id": r.ID}).ok(t)
	return r
}

// =====================================================================================
// Part 1: the production adapter against the real schema
// =====================================================================================

func TestAdapter_UsersAndSessions(t *testing.T) {
	db, _ := setup(t)
	suffix, _ := secret.RandomHex(4)
	email := "adapter-" + suffix + "@test.co"

	u, err := db.InsertUser(bg, domain.User{Name: "Adapter", Email: email, PasswordHash: "hash", Role: domain.RoleUser})
	if err != nil || u.ID == "" {
		t.Fatalf("insert: %+v %v", u, err)
	}
	t.Cleanup(func() {
		gql(t, "admin", `mutation($e:String!){delete_users(where:{email:{_eq:$e}}){affected_rows}}`, map[string]any{"e": email})
	})

	byEmail, err := db.GetUserByEmail(bg, email)
	if err != nil || byEmail.ID != u.ID || byEmail.PasswordHash != "hash" || byEmail.Role != "user" {
		t.Fatalf("by email: %+v %v", byEmail, err)
	}
	if byID, err := db.GetUserByID(bg, u.ID); err != nil || byID.Email != email {
		t.Fatalf("by id: %+v %v", byID, err)
	}
	if _, err := db.GetUserByEmail(bg, "nobody-"+suffix+"@test.co"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("missing user: %v", err)
	}

	// The database itself refuses duplicates and non-normalised emails.
	if _, err := db.InsertUser(bg, domain.User{Name: "Again", Email: email, PasswordHash: "h", Role: "user"}); err == nil {
		t.Fatal("duplicate email accepted")
	}
	if _, err := db.InsertUser(bg, domain.User{Name: "Upper", Email: "UPPER-" + suffix + "@test.co", PasswordHash: "h", Role: "user"}); err == nil {
		t.Fatal("non-lowercase email accepted")
	}
	if _, err := db.InsertUser(bg, domain.User{Name: "Root", Email: "root-" + suffix + "@test.co", PasswordHash: "h", Role: "superuser"}); err == nil {
		t.Fatal("unknown role accepted")
	}

	// Refresh tokens: single use, and expired ones are refused.
	if err := db.StoreRefreshToken(bg, u.ID, "tok-"+suffix, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got, err := db.ConsumeRefreshToken(bg, "tok-"+suffix); err != nil || got != u.ID {
		t.Fatalf("consume: %q %v", got, err)
	}
	if _, err := db.ConsumeRefreshToken(bg, "tok-"+suffix); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("a refresh token must work once: %v", err)
	}
	if err := db.StoreRefreshToken(bg, u.ID, "old-"+suffix, time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ConsumeRefreshToken(bg, "old-"+suffix); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("expired token accepted: %v", err)
	}
	if err := db.StoreRefreshToken(bg, u.ID, "a-"+suffix, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := db.RevokeAllRefreshTokens(bg, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ConsumeRefreshToken(bg, "a-"+suffix); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("revoked token accepted: %v", err)
	}

	// Password reset.
	if err := db.StorePasswordResetRequest(bg, u.ID, "reset-"+suffix, time.Hour); err != nil {
		t.Fatal(err)
	}
	if got, err := db.ConsumePasswordResetToken(bg, "reset-"+suffix); err != nil || got != u.ID {
		t.Fatalf("reset: %q %v", got, err)
	}
	if _, err := db.ConsumePasswordResetToken(bg, "reset-"+suffix); !errors.Is(err, domain.ErrInvalidResetToken) {
		t.Fatalf("reset token reusable: %v", err)
	}
	if err := db.UpdateUserPassword(bg, u.ID, "newhash"); err != nil {
		t.Fatal(err)
	}
	if got, _ := db.GetUserByID(bg, u.ID); got.PasswordHash != "newhash" {
		t.Fatal("password not updated")
	}
	if err := db.UpdateUserPassword(bg, "00000000-0000-0000-0000-000000000000", "x"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("unknown user: %v", err)
	}
}

func TestAdapter_RecipesImagesAndPurchases(t *testing.T) {
	db, tokens := setup(t)
	chef := newPerson(t, db, tokens, "Chef")
	buyer := newPerson(t, db, tokens, "Buyer")
	r := newRecipe(t, db, chef, "Doro Wat", "150")

	if r.ID == 0 || len(r.Images) != 2 || !r.Images[0].IsFeatured || r.Images[1].IsFeatured {
		t.Fatalf("insert: %+v", r)
	}
	got, err := db.GetRecipe(bg, r.ID)
	if err != nil || got.OwnerID != chef.user.ID || got.Price != "150.00" || got.Title != "Doro Wat" {
		t.Fatalf("get: %+v %v", got, err)
	}
	if _, err := db.GetRecipe(bg, 99999999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing recipe: %v", err)
	}

	img, owner, err := db.GetRecipeImageWithOwner(bg, r.Images[1].ID)
	if err != nil || owner != chef.user.ID || img.RecipeID != r.ID {
		t.Fatalf("image: %+v %q %v", img, owner, err)
	}

	// Featured switch: exactly one featured image afterwards.
	if err := db.UpdateFeaturedImage(bg, r.ID, r.Images[1].ID); err != nil {
		t.Fatal(err)
	}
	res := gql(t, "admin", `query($id:Int!){recipe_images(where:{recipe_id:{_eq:$id},is_featured:{_eq:true}}){id}}`, map[string]any{"id": r.ID}).ok(t)
	if res.rows(t, "recipe_images") != 1 {
		t.Fatal("exactly one image must be featured")
	}
	other := newRecipe(t, db, chef, "Other", "")
	if err := db.UpdateFeaturedImage(bg, r.ID, other.Images[0].ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("an image from another recipe must be refused: %v", err)
	}
	if err := db.DeleteRecipeImage(bg, r.Images[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := db.DeleteRecipeImage(bg, r.Images[0].ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second delete: %v", err)
	}

	// Purchases: pending -> success exactly once.
	ref := "bp-int-" + strings.ToLower(buyer.user.ID[:8])
	if err := db.InsertPendingPurchase(bg, domain.Purchase{UserID: buyer.user.ID, RecipeID: r.ID, Amount: "150.00", TxRef: ref}); err != nil {
		t.Fatal(err)
	}
	p, err := db.GetPurchaseByTxRef(bg, ref)
	if err != nil || p.Status != domain.PurchasePending || p.Amount != "150.00" || p.RecipeID != r.ID || p.UserID != buyer.user.ID {
		t.Fatalf("purchase: %+v %v", p, err)
	}
	if has, _ := db.HasSuccessfulPurchase(bg, buyer.user.ID, r.ID); has {
		t.Fatal("a pending purchase must not count as owned")
	}
	if changed, err := db.SetPendingPurchaseStatus(bg, ref, domain.PurchaseSuccess); err != nil || !changed {
		t.Fatalf("first transition: %v %v", changed, err)
	}
	if changed, err := db.SetPendingPurchaseStatus(bg, ref, domain.PurchaseSuccess); err != nil || changed {
		t.Fatalf("second transition must be a no-op: %v %v", changed, err)
	}
	if has, _ := db.HasSuccessfulPurchase(bg, buyer.user.ID, r.ID); !has {
		t.Fatal("a successful purchase must count as owned")
	}
	if err := db.InsertPendingPurchase(bg, domain.Purchase{UserID: buyer.user.ID, RecipeID: r.ID, Amount: "150.00", TxRef: ref}); err == nil {
		t.Fatal("duplicate tx_ref accepted")
	}
	// A recipe that has been bought cannot be deleted out from under the buyer.
	gql(t, "admin", `mutation($id:Int!){delete_recipes_by_pk(id:$id){id}}`, map[string]any{"id": r.ID}).denied(t, "deleting a purchased recipe")
}

// =====================================================================================
// Part 2: permissions, using real JWTs
// =====================================================================================

func TestPermissions_PublicAndPrivateData(t *testing.T) {
	db, tokens := setup(t)
	alice := newPerson(t, db, tokens, "Alice")
	bob := newPerson(t, db, tokens, "Bob")
	r := newRecipe(t, db, alice, "Public Soup", "")

	// Anyone may browse recipes and categories.
	gql(t, "", `{ recipes(limit:1){id title} categories{id} }`, nil).ok(t)

	// Secrets are not reachable by any role.
	for who, tok := range map[string]string{"anonymous": "", "user": bob.token} {
		gql(t, tok, `{ users{ password } }`, nil).denied(t, who+" reading password hashes")
		gql(t, tok, `{ users{ email } }`, nil).denied(t, who+" reading emails")
		gql(t, tok, `{ refresh_tokens{ token } }`, nil).denied(t, who+" reading refresh tokens")
		gql(t, tok, `{ reset_requests{ token } }`, nil).denied(t, who+" reading reset tokens")
	}
	// ...but public profiles (for "browse by creator") are.
	gql(t, "", `query($id:uuid!){ users_by_pk(id:$id){ id name recipes{ id } } }`, map[string]any{"id": alice.user.ID}).ok(t)

	// Nobody can mint an account or sessions through Hasura.
	gql(t, bob.token, `mutation { insert_users_one(object:{name:"Mallory",email:"m@test.co",password:"x",role:"admin"}){id} }`, nil).denied(t, "creating a user")
	gql(t, bob.token, `mutation($u:uuid!){ update_users(where:{id:{_eq:$u}},_set:{role:"admin"}){affected_rows} }`, map[string]any{"u": bob.user.ID}).denied(t, "promoting oneself to admin")

	// Photos are read-only for users (the Go service owns them).
	gql(t, alice.token, `mutation($id:Int!){ delete_recipe_images(where:{recipe_id:{_eq:$id}}){affected_rows} }`, map[string]any{"id": r.ID}).denied(t, "deleting images through Hasura")
	gql(t, alice.token, `mutation($id:Int!){ insert_recipe_images_one(object:{recipe_id:$id,image_url:"https://evil.example/x.jpg"}){id} }`, map[string]any{"id": r.ID}).denied(t, "adding an arbitrary image URL")
}

func TestPermissions_PremiumContentIsGated(t *testing.T) {
	db, tokens := setup(t)
	chef := newPerson(t, db, tokens, "Chef")
	buyer := newPerson(t, db, tokens, "Buyer")
	stranger := newPerson(t, db, tokens, "Stranger")
	premium := newRecipe(t, db, chef, "Premium Dish", "150")
	free := newRecipe(t, db, chef, "Free Dish", "")

	q := `query($id:Int!){ recipe_steps(where:{recipe_id:{_eq:$id}}){id} recipe_ingredients(where:{recipe_id:{_eq:$id}}){id} }`
	count := func(token string, id int) int {
		res := gql(t, token, q, map[string]any{"id": id}).ok(t)
		return res.rows(t, "recipe_steps") + res.rows(t, "recipe_ingredients")
	}

	// The recipe itself, its price and its photos are public (that is the shop window)...
	res := gql(t, "", `query($id:Int!){ recipes_by_pk(id:$id){ title price recipe_images{ image_url } } }`, map[string]any{"id": premium.ID}).ok(t)
	if !strings.Contains(string(res.Data["recipes_by_pk"]), "Premium Dish") {
		t.Fatalf("premium recipe summary should be public: %s", res.Data["recipes_by_pk"])
	}

	// ...its method and ingredients are not.
	if n := count("", premium.ID); n != 0 {
		t.Fatalf("anonymous sees %d premium rows", n)
	}
	if n := count(stranger.token, premium.ID); n != 0 {
		t.Fatalf("a non-buyer sees %d premium rows", n)
	}
	if n := count(chef.token, premium.ID); n != 2 {
		t.Fatalf("the owner must see their own content, saw %d", n)
	}
	// Free recipes are open to everyone.
	if n := count("", free.ID); n != 2 {
		t.Fatalf("free content hidden from anonymous: %d", n)
	}

	// A pending purchase unlocks nothing; a successful one unlocks exactly that recipe.
	ref := "bp-gate-" + strings.ToLower(buyer.user.ID[:8])
	if err := db.InsertPendingPurchase(bg, domain.Purchase{UserID: buyer.user.ID, RecipeID: premium.ID, Amount: "150.00", TxRef: ref}); err != nil {
		t.Fatal(err)
	}
	if n := count(buyer.token, premium.ID); n != 0 {
		t.Fatalf("a PENDING purchase unlocked %d rows", n)
	}
	if _, err := db.SetPendingPurchaseStatus(bg, ref, domain.PurchaseSuccess); err != nil {
		t.Fatal(err)
	}
	if n := count(buyer.token, premium.ID); n != 2 {
		t.Fatalf("a paid purchase must unlock the content, saw %d", n)
	}
	if n := count(stranger.token, premium.ID); n != 0 {
		t.Fatalf("one person's purchase unlocked it for another: %d", n)
	}
}

func TestPermissions_PurchasesCannotBeForged(t *testing.T) {
	db, tokens := setup(t)
	chef := newPerson(t, db, tokens, "Chef")
	buyer := newPerson(t, db, tokens, "Buyer")
	other := newPerson(t, db, tokens, "Other")
	premium := newRecipe(t, db, chef, "Premium", "150")

	// Writing a "paid" purchase would bypass payment entirely.
	gql(t, buyer.token, `mutation($u:uuid!,$r:Int!){ insert_purchases_one(object:{user_id:$u,recipe_id:$r,amount:"1",status:"success",tx_ref:"forged"}){id} }`,
		map[string]any{"u": buyer.user.ID, "r": premium.ID}).denied(t, "inserting a purchase")

	ref := "bp-own-" + strings.ToLower(buyer.user.ID[:8])
	if err := db.InsertPendingPurchase(bg, domain.Purchase{UserID: buyer.user.ID, RecipeID: premium.ID, Amount: "150.00", TxRef: ref}); err != nil {
		t.Fatal(err)
	}
	gql(t, buyer.token, `mutation($ref:String!){ update_purchases(where:{tx_ref:{_eq:$ref}},_set:{status:"success"}){affected_rows} }`, map[string]any{"ref": ref}).denied(t, "marking a purchase paid")

	// A user sees only their own purchases, and never the payment reference.
	mine := gql(t, buyer.token, `{ purchases{ id status } }`, nil).ok(t)
	if mine.rows(t, "purchases") != 1 {
		t.Fatal("buyer should see exactly their own purchase")
	}
	if n := gql(t, other.token, `{ purchases{ id } }`, nil).ok(t).rows(t, "purchases"); n != 0 {
		t.Fatalf("another user sees %d purchases", n)
	}
	gql(t, buyer.token, `{ purchases{ tx_ref } }`, nil).denied(t, "reading tx_ref")
	gql(t, "", `{ purchases{ id } }`, nil).denied(t, "anonymous reading purchases")
}

func TestPermissions_OwnershipOfRecipes(t *testing.T) {
	db, tokens := setup(t)
	alice := newPerson(t, db, tokens, "Alice")
	bob := newPerson(t, db, tokens, "Bob")

	// Creating: the author is taken from the token, and cannot be chosen.
	created := gql(t, alice.token, `mutation {
		insert_recipes_one(object:{
			title:"Alice's Stew", description:"d", prep_minutes:10, cook_minutes:35, servings:4, category_id:5,
			recipe_steps:{data:[{position:1,instruction:"Chop"},{position:2,instruction:"Simmer",duration_minutes:30}]},
			recipe_ingredients:{data:[{position:1,name:"Onion",quantity:2,unit:"pcs"},{position:2,name:"Salt"}]},
			recipe_tags:{data:[{tag:"vegan"}]}
		}){ id user_id total_minutes recipe_steps{id} recipe_ingredients{id} }
	}`, nil).ok(t)
	var rec struct {
		ID           int `json:"id"`
		UserID       string
		TotalMinutes int        `json:"total_minutes"`
		Steps        []struct{} `json:"recipe_steps"`
		Ingredients  []struct{} `json:"recipe_ingredients"`
	}
	raw := created.Data["insert_recipes_one"]
	json.Unmarshal(raw, &rec)
	var withUser struct {
		UserID string `json:"user_id"`
	}
	json.Unmarshal(raw, &withUser)
	t.Cleanup(func() {
		gql(t, "admin", `mutation($id:Int!){delete_recipes_by_pk(id:$id){id}}`, map[string]any{"id": rec.ID})
	})
	if withUser.UserID != alice.user.ID {
		t.Fatalf("author must come from the token: %q", withUser.UserID)
	}
	if rec.TotalMinutes != 45 || len(rec.Steps) != 2 || len(rec.Ingredients) != 2 {
		t.Fatalf("generated total_minutes / nested inserts: %+v", rec)
	}
	gql(t, alice.token, `mutation { insert_recipes_one(object:{title:"x", user_id:"`+bob.user.ID+`"}){id} }`, nil).denied(t, "creating a recipe as someone else")
	gql(t, alice.token, `mutation { insert_recipes_one(object:{title:"x", rating_average:5}){id} }`, nil).denied(t, "setting the rating directly")
	gql(t, alice.token, `mutation { insert_recipes_one(object:{title:"", description:""}){id} }`, nil).denied(t, "an empty title")
	gql(t, alice.token, `mutation { insert_recipes_one(object:{title:"x", difficulty:"impossible"}){id} }`, nil).denied(t, "an unknown difficulty")

	// Editing and deleting: only your own.
	vars := map[string]any{"id": rec.ID}
	if n := gql(t, alice.token, `mutation($id:Int!){ update_recipes(where:{id:{_eq:$id}},_set:{title:"Renamed"}){affected_rows} }`, vars).ok(t).affected(t, "update_recipes"); n != 1 {
		t.Fatalf("owner update affected %d", n)
	}
	if n := gql(t, bob.token, `mutation($id:Int!){ update_recipes(where:{id:{_eq:$id}},_set:{title:"Hacked"}){affected_rows} }`, vars).ok(t).affected(t, "update_recipes"); n != 0 {
		t.Fatalf("a stranger edited someone's recipe (%d rows)", n)
	}
	if n := gql(t, bob.token, `mutation($id:Int!){ delete_recipe_steps(where:{recipe_id:{_eq:$id}}){affected_rows} }`, vars).ok(t).affected(t, "delete_recipe_steps"); n != 0 {
		t.Fatalf("a stranger deleted steps (%d rows)", n)
	}
	gql(t, bob.token, `mutation($id:Int!){ insert_recipe_steps_one(object:{recipe_id:$id,position:9,instruction:"vandalism"}){id} }`, vars).denied(t, "adding a step to someone else's recipe")
	if n := gql(t, bob.token, `mutation($id:Int!){ delete_recipes(where:{id:{_eq:$id}}){affected_rows} }`, vars).ok(t).affected(t, "delete_recipes"); n != 0 {
		t.Fatalf("a stranger deleted someone's recipe (%d rows)", n)
	}
	gql(t, alice.token, `mutation($id:Int!){ update_recipes(where:{id:{_eq:$id}},_set:{user_id:"`+bob.user.ID+`"}){affected_rows} }`, vars).denied(t, "handing the recipe to someone else")

	// Step order is enforced.
	gql(t, alice.token, `mutation($id:Int!){ insert_recipe_steps_one(object:{recipe_id:$id,position:1,instruction:"dup"}){id} }`, vars).denied(t, "two steps at the same position")

	if n := gql(t, alice.token, `mutation($id:Int!){ delete_recipes(where:{id:{_eq:$id}}){affected_rows} }`, vars).ok(t).affected(t, "delete_recipes"); n != 1 {
		t.Fatalf("owner delete affected %d", n)
	}
}

func TestPermissions_SocialFeatures(t *testing.T) {
	db, tokens := setup(t)
	alice := newPerson(t, db, tokens, "Alice")
	bob := newPerson(t, db, tokens, "Bob")
	r := newRecipe(t, db, alice, "Social Dish", "")
	vars := map[string]any{"id": r.ID}

	// Likes: public counts, one per person, only your own can be removed.
	gql(t, bob.token, `mutation($id:Int!){ insert_likes_one(object:{recipe_id:$id}){recipe_id} }`, vars).ok(t)
	gql(t, bob.token, `mutation($id:Int!){ insert_likes_one(object:{recipe_id:$id}){recipe_id} }`, vars).denied(t, "liking twice")
	likes := gql(t, "", `query($id:Int!){ likes_aggregate(where:{recipe_id:{_eq:$id}}){aggregate{count}} }`, vars).ok(t)
	var agg struct {
		Aggregate struct{ Count int } `json:"aggregate"`
	}
	json.Unmarshal(likes.Data["likes_aggregate"], &agg)
	if agg.Aggregate.Count != 1 {
		t.Fatalf("anonymous should see the like count: %s", likes.Data["likes_aggregate"])
	}
	gql(t, "", `mutation($id:Int!){ insert_likes_one(object:{recipe_id:$id}){recipe_id} }`, vars).denied(t, "anonymous liking")
	if n := gql(t, alice.token, `mutation($id:Int!){ delete_likes(where:{recipe_id:{_eq:$id}}){affected_rows} }`, vars).ok(t).affected(t, "delete_likes"); n != 0 {
		t.Fatalf("removed someone else's like: %d", n)
	}

	// Bookmarks are private.
	gql(t, bob.token, `mutation($id:Int!){ insert_bookmarks_one(object:{recipe_id:$id}){recipe_id} }`, vars).ok(t)
	if n := gql(t, bob.token, `{ bookmarks{recipe_id} }`, nil).ok(t).rows(t, "bookmarks"); n != 1 {
		t.Fatalf("own bookmarks: %d", n)
	}
	if n := gql(t, alice.token, `{ bookmarks{recipe_id} }`, nil).ok(t).rows(t, "bookmarks"); n != 0 {
		t.Fatalf("someone else's bookmarks are visible: %d", n)
	}
	gql(t, "", `{ bookmarks{recipe_id} }`, nil).denied(t, "anonymous reading bookmarks")

	// Comments: author comes from the token; only the author may edit or delete.
	c := gql(t, bob.token, `mutation($id:Int!){ insert_comments_one(object:{recipe_id:$id,body:"Delicious!"}){id user_id} }`, vars).ok(t)
	var cm struct {
		ID     int    `json:"id"`
		UserID string `json:"user_id"`
	}
	json.Unmarshal(c.Data["insert_comments_one"], &cm)
	if cm.UserID != bob.user.ID {
		t.Fatalf("comment author %q", cm.UserID)
	}
	gql(t, bob.token, `mutation($id:Int!){ insert_comments_one(object:{recipe_id:$id,body:"   "}){id} }`, vars).denied(t, "a blank comment")
	cvars := map[string]any{"c": cm.ID}
	if n := gql(t, alice.token, `mutation($c:Int!){ update_comments(where:{id:{_eq:$c}},_set:{body:"edited"}){affected_rows} }`, cvars).ok(t).affected(t, "update_comments"); n != 0 {
		t.Fatalf("edited someone else's comment: %d", n)
	}
	if n := gql(t, bob.token, `mutation($c:Int!){ update_comments(where:{id:{_eq:$c}},_set:{body:"edited"}){affected_rows} }`, cvars).ok(t).affected(t, "update_comments"); n != 1 {
		t.Fatalf("author edit: %d", n)
	}
	gql(t, alice.token, `mutation($c:Int!){ update_comments(where:{id:{_eq:$c}},_set:{user_id:"`+alice.user.ID+`"}){affected_rows} }`, cvars).denied(t, "changing a comment's author")

	// Ratings: 1-5, one per person, never your own recipe.
	gql(t, bob.token, `mutation($id:Int!){ insert_ratings_one(object:{recipe_id:$id,rating:5}){rating} }`, vars).ok(t)
	gql(t, bob.token, `mutation($id:Int!){ insert_ratings_one(object:{recipe_id:$id,rating:4}){rating} }`, vars).denied(t, "rating twice")
	gql(t, alice.token, `mutation($id:Int!){ insert_ratings_one(object:{recipe_id:$id,rating:5}){rating} }`, vars).denied(t, "rating your own recipe")
	gql(t, bob.token, `mutation($id:Int!){ update_ratings(where:{recipe_id:{_eq:$id}},_set:{rating:9}){affected_rows} }`, vars).denied(t, "a rating of 9")
	if n := gql(t, bob.token, `mutation($id:Int!){ update_ratings(where:{recipe_id:{_eq:$id}},_set:{rating:4}){affected_rows} }`, vars).ok(t).affected(t, "update_ratings"); n != 1 {
		t.Fatalf("changing own rating: %d", n)
	}
	_ = fmt.Sprint
}
