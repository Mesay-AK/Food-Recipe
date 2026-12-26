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
	r := insertRecipe(t, owner.user.ID, title, []domain.RecipeImage{
		{URL: "https://res.cloudinary.com/demo/image/upload/v1/a.jpg", IsFeatured: true},
		{URL: "https://res.cloudinary.com/demo/image/upload/v1/b.jpg"},
	})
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

	// Featured switch (a DB trigger): exactly one image is featured afterwards.
	gql(t, "admin", `mutation($id:Int!){update_recipe_images_by_pk(pk_columns:{id:$id},_set:{is_featured:true}){id}}`, map[string]any{"id": r.Images[1].ID}).ok(t)
	res := gql(t, "admin", `query($id:Int!){recipe_images(where:{recipe_id:{_eq:$id},is_featured:{_eq:true}}){id}}`, map[string]any{"id": r.ID}).ok(t)
	if res.rows(t, "recipe_images") != 1 {
		t.Fatal("exactly one image must be featured")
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
	// Who liked what is private: visitors cannot read the table, and others see only their own rows.
	// The public count comes from the like_count computed field instead.
	gql(t, "", `query($id:Int!){ likes(where:{recipe_id:{_eq:$id}}){user_id} }`, vars).denied(t, "anonymous reading likes")
	if n := gql(t, alice.token, `query($id:Int!){ likes(where:{recipe_id:{_eq:$id}}){user_id} }`, vars).ok(t).rows(t, "likes"); n != 0 {
		t.Fatalf("alice can see %d of bob's likes", n)
	}
	if n := gql(t, bob.token, `query($id:Int!){ likes(where:{recipe_id:{_eq:$id}}){user_id} }`, vars).ok(t).rows(t, "likes"); n != 1 {
		t.Fatalf("bob sees %d of his own likes", n)
	}
	if got := obj(t, "", `query($id:Int!){ recipes_by_pk(id:$id){ like_count } }`, vars, "recipes_by_pk"); got["like_count"] != 1.0 {
		t.Fatalf("anonymous should see the like count: %v", got)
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

// =====================================================================================
// Part 3: triggers, functions and computed fields (hasura/migrations 6 and 7)
// =====================================================================================

// obj runs a query and returns the object under `field`.
func obj(t *testing.T, token, query string, vars map[string]any, field string) map[string]any {
	t.Helper()
	res := gql(t, token, query, vars).ok(t)
	var m map[string]any
	if err := json.Unmarshal(res.Data[field], &m); err != nil {
		t.Fatalf("%s: %v (%s)", field, err, res.Data[field])
	}
	return m
}

// titles returns the "title" of every row under `field`, in order.
func titles(t *testing.T, res gqlResult, field string) []string {
	t.Helper()
	var rows []struct{ Title string }
	if err := json.Unmarshal(res.Data[field], &rows); err != nil {
		t.Fatalf("%s: %v", field, err)
	}
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Title
	}
	return out
}

func indexOf(list []string, want string) int {
	for i, v := range list {
		if v == want {
			return i
		}
	}
	return -1
}

func TestTriggers_RatingsKeepTheRecipeAverageInStep(t *testing.T) {
	db, tokens := setup(t)
	chef := newPerson(t, db, tokens, "Chef")
	bob := newPerson(t, db, tokens, "Bob")
	carol := newPerson(t, db, tokens, "Carol")
	r := newRecipe(t, db, chef, "Rated Dish", "")
	vars := map[string]any{"id": r.ID}

	state := func() (avg any, count float64) {
		m := obj(t, "", `query($id:Int!){ recipes_by_pk(id:$id){ rating_average rating_count } }`, vars, "recipes_by_pk")
		return m["rating_average"], m["rating_count"].(float64)
	}
	if avg, n := state(); avg != nil || n != 0 {
		t.Fatalf("a new recipe has no rating: %v %v", avg, n)
	}

	rate := func(p person, stars int) {
		gql(t, p.token, `mutation($id:Int!,$s:smallint!){ insert_ratings_one(object:{recipe_id:$id,rating:$s},on_conflict:{constraint:ratings_pkey,update_columns:[rating]}){rating} }`,
			map[string]any{"id": r.ID, "s": stars}).ok(t)
	}
	rate(bob, 5)
	rate(carol, 2)
	if avg, n := state(); avg != 3.5 || n != 2 {
		t.Fatalf("5 and 2 should average 3.5 over 2 ratings, got %v over %v", avg, n)
	}
	rate(bob, 4) // changing a rating changes the average
	if avg, n := state(); avg != 3.0 || n != 2 {
		t.Fatalf("after bob changes 5->4: %v over %v", avg, n)
	}
	gql(t, carol.token, `mutation($id:Int!){ delete_ratings(where:{recipe_id:{_eq:$id}}){affected_rows} }`, vars).ok(t)
	if avg, n := state(); avg != 4.0 || n != 1 {
		t.Fatalf("after carol removes hers: %v over %v", avg, n)
	}
	gql(t, bob.token, `mutation($id:Int!){ delete_ratings(where:{recipe_id:{_eq:$id}}){affected_rows} }`, vars).ok(t)
	if avg, n := state(); avg != nil || n != 0 {
		t.Fatalf("with no ratings the average is empty again: %v %v", avg, n)
	}

	// A rating is not an edit of the recipe: updated_at must not move.
	before := obj(t, "admin", `query($id:Int!){ recipes_by_pk(id:$id){ updated_at } }`, vars, "recipes_by_pk")["updated_at"]
	rate(bob, 3)
	after := obj(t, "admin", `query($id:Int!){ recipes_by_pk(id:$id){ updated_at } }`, vars, "recipes_by_pk")["updated_at"]
	if before != after {
		t.Fatalf("rating moved updated_at: %v -> %v", before, after)
	}
	// Clients cannot write the derived columns themselves (checked in the permission tests); the
	// database also keeps them honest when an admin edits a rating directly.
	gql(t, "admin", `mutation($id:Int!){ update_ratings(where:{recipe_id:{_eq:$id}},_set:{rating:1}){affected_rows} }`, vars).ok(t)
	if avg, _ := state(); avg != 1.0 {
		t.Fatalf("admin edit not reflected: %v", avg)
	}
}

func TestTriggers_UpdatedAtMovesOnRealEditsOnly(t *testing.T) {
	db, tokens := setup(t)
	chef := newPerson(t, db, tokens, "Chef")
	r := newRecipe(t, db, chef, "Edited Dish", "")
	vars := map[string]any{"id": r.ID}
	read := func() (created, updated string) {
		m := obj(t, "admin", `query($id:Int!){ recipes_by_pk(id:$id){ created_at updated_at } }`, vars, "recipes_by_pk")
		return m["created_at"].(string), m["updated_at"].(string)
	}
	created, updated := read()
	if created != updated {
		t.Fatalf("a new row starts with updated_at = created_at: %s %s", created, updated)
	}
	gql(t, chef.token, `mutation($id:Int!){ update_recipes_by_pk(pk_columns:{id:$id},_set:{title:"Edited Dish v2"}){id} }`, vars).ok(t)
	if _, after := read(); after <= updated {
		t.Fatalf("editing the title must move updated_at: %s -> %s", updated, after)
	}
}

func TestTriggers_ExactlyOneFeaturedPhoto(t *testing.T) {
	db, tokens := setup(t)
	chef := newPerson(t, db, tokens, "Chef")
	r := newRecipe(t, db, chef, "Photo Dish", "") // two photos, first featured
	vars := map[string]any{"id": r.ID}

	featured := func() []int {
		res := gql(t, "admin", `query($id:Int!){ recipe_images(where:{recipe_id:{_eq:$id},is_featured:{_eq:true}}){ id } }`, vars).ok(t)
		var rows []struct{ ID int }
		json.Unmarshal(res.Data["recipe_images"], &rows)
		ids := make([]int, len(rows))
		for i, r := range rows {
			ids[i] = r.ID
		}
		return ids
	}
	if got := featured(); len(got) != 1 || got[0] != r.Images[0].ID {
		t.Fatalf("initial cover: %v", got)
	}

	// Featuring another photo un-features the old cover, with no second statement needed.
	gql(t, "admin", `mutation($i:Int!){ update_recipe_images_by_pk(pk_columns:{id:$i},_set:{is_featured:true}){id} }`, map[string]any{"i": r.Images[1].ID}).ok(t)
	if got := featured(); len(got) != 1 || got[0] != r.Images[1].ID {
		t.Fatalf("after switching the cover: %v", got)
	}

	// Un-featuring the only cover is undone: a recipe with photos always has a cover.
	gql(t, "admin", `mutation($i:Int!){ update_recipe_images_by_pk(pk_columns:{id:$i},_set:{is_featured:false}){id} }`, map[string]any{"i": r.Images[1].ID}).ok(t)
	if got := featured(); len(got) != 1 {
		t.Fatalf("a recipe must keep a cover: %v", got)
	}

	// Deleting the cover promotes the remaining photo.
	cover := featured()[0]
	gql(t, "admin", `mutation($i:Int!){ delete_recipe_images_by_pk(id:$i){ id } }`, map[string]any{"i": cover}).ok(t)
	if got := featured(); len(got) != 1 || got[0] == cover {
		t.Fatalf("after deleting the cover: %v", got)
	}

	// The first photo of a recipe becomes its cover even if nobody said so.
	bare := gql(t, "admin", `mutation($u:uuid!){ insert_recipes_one(object:{user_id:$u,title:"Bare",recipe_images:{data:[
		{image_url:"https://res.cloudinary.com/demo/image/upload/v1/x.jpg"},
		{image_url:"https://res.cloudinary.com/demo/image/upload/v1/y.jpg"}]}}){ id recipe_images(order_by:{id:asc}){ id is_featured } } }`,
		map[string]any{"u": chef.user.ID}).ok(t)
	var out struct {
		Images []struct {
			Featured bool `json:"is_featured"`
		} `json:"recipe_images"`
	}
	json.Unmarshal(bare.Data["insert_recipes_one"], &out)
	if len(out.Images) != 2 || !out.Images[0].Featured || out.Images[1].Featured {
		t.Fatalf("the first photo should become the cover: %+v", out.Images)
	}
}

func TestFunctions_SearchRecipes(t *testing.T) {
	db, tokens := setup(t)
	chef := newPerson(t, db, tokens, "Chef")
	buyer := newPerson(t, db, tokens, "Buyer")
	stranger := newPerson(t, db, tokens, "Stranger")

	free := newRecipe(t, db, chef, "Quokka Stew", "")
	gql(t, "admin", `mutation($id:Int!){ update_recipes_by_pk(pk_columns:{id:$id},_set:{description:"A hearty winter pot"}){id} update_recipe_ingredients(where:{recipe_id:{_eq:$id}},_set:{name:"Zanzibar spice"}){affected_rows} }`, map[string]any{"id": free.ID}).ok(t)
	premium := newRecipe(t, db, chef, "Velvet Curry", "150")
	gql(t, "admin", `mutation($id:Int!){ update_recipe_ingredients(where:{recipe_id:{_eq:$id}},_set:{name:"Saffron threads"}){affected_rows} }`, map[string]any{"id": premium.ID}).ok(t)

	search := func(token, term string) []string {
		res := gql(t, token, `query($s:String!){ search_recipes(args:{search:$s}){ id title } }`, map[string]any{"s": term}).ok(t)
		return titles(t, res, "search_recipes")
	}
	has := func(list []string, title string) bool { return indexOf(list, title) >= 0 }

	if !has(search("", "quokka"), "Quokka Stew") || !has(search("", "QUOKKA"), "Quokka Stew") {
		t.Fatal("title search must work for anonymous visitors, case-insensitively")
	}
	if !has(search("", "winter pot"), "Quokka Stew") {
		t.Fatal("description search")
	}
	if !has(search("", "zanzibar"), "Quokka Stew") {
		t.Fatal("ingredient search on a free recipe")
	}
	// Similar-sounding titles (trigram similarity) still match.
	if !has(search("", "Quokka Stw"), "Quokka Stew") {
		t.Fatal("near-miss titles should match")
	}
	if got := search("", "   "); len(got) != 0 {
		t.Fatalf("a blank search returns nothing: %v", got)
	}
	// LIKE wildcards are literal characters, not patterns.
	if got := search("", "%"); len(got) != 0 {
		t.Fatalf("%% must not match everything: %v", got)
	}
	if got := search("", "_"); len(got) != 0 {
		t.Fatalf("_ must not match everything: %v", got)
	}

	// The premium recipe is findable by title, but its INGREDIENTS are not searchable by people
	// who cannot read them (otherwise searching would leak what the paywall hides).
	if !has(search("", "velvet"), "Velvet Curry") {
		t.Fatal("premium titles are public")
	}
	for who, tok := range map[string]string{"anonymous": "", "stranger": stranger.token} {
		if has(search(tok, "saffron"), "Velvet Curry") {
			t.Fatalf("%s found a premium recipe by its hidden ingredient", who)
		}
	}
	if !has(search(chef.token, "saffron"), "Velvet Curry") {
		t.Fatal("the owner can search their own ingredients")
	}
	ref := "bp-search-" + strings.ToLower(buyer.user.ID[:8])
	if err := db.InsertPendingPurchase(bg, domain.Purchase{UserID: buyer.user.ID, RecipeID: premium.ID, Amount: "150.00", TxRef: ref}); err != nil {
		t.Fatal(err)
	}
	if has(search(buyer.token, "saffron"), "Velvet Curry") {
		t.Fatal("a pending purchase must not unlock ingredient search")
	}
	if _, err := db.SetPendingPurchaseStatus(bg, ref, domain.PurchaseSuccess); err != nil {
		t.Fatal(err)
	}
	if !has(search(buyer.token, "saffron"), "Velvet Curry") {
		t.Fatal("a buyer can search the recipe they own")
	}
}

func TestFunctions_RelatedRecipes(t *testing.T) {
	db, tokens := setup(t)
	chef := newPerson(t, db, tokens, "Chef")
	mk := func(title string, category int, tags ...string) int {
		tagRows := ""
		for _, tg := range tags {
			tagRows += fmt.Sprintf(`{tag:"%s"},`, tg)
		}
		res := gql(t, "admin", fmt.Sprintf(`mutation($u:uuid!){ insert_recipes_one(object:{user_id:$u,title:"%s",category_id:%d,recipe_tags:{data:[%s]}}){id} }`, title, category, tagRows),
			map[string]any{"u": chef.user.ID}).ok(t)
		var r struct{ ID int }
		json.Unmarshal(res.Data["insert_recipes_one"], &r)
		return r.ID
	}
	// Category 10 is not used by any other test, so these are the only recipes in it.
	a := mk("Rel A", 10, "vegan", "spicy")
	mk("Rel B same category", 10, "vegan")
	mk("Rel C two tags", 9, "vegan", "spicy")
	mk("Rel D nothing", 9)

	res := gql(t, "", `query($id:Int!){ related_recipes(args:{for_recipe:$id}, limit: 50){ id title } }`, map[string]any{"id": a}).ok(t)
	got := titles(t, res, "related_recipes")
	if indexOf(got, "Rel A") >= 0 {
		t.Fatalf("a recipe is not related to itself: %v", got)
	}
	b, c, d := indexOf(got, "Rel B same category"), indexOf(got, "Rel C two tags"), indexOf(got, "Rel D nothing")
	if b < 0 || c < 0 || d < 0 || !(b < c && c < d) {
		t.Fatalf("order should be same category, then shared tags, then the rest: %v", got)
	}
}

func TestComputedFields(t *testing.T) {
	db, tokens := setup(t)
	chef := newPerson(t, db, tokens, "Chef")
	bob := newPerson(t, db, tokens, "Bob")
	buyer := newPerson(t, db, tokens, "Buyer")
	stranger := newPerson(t, db, tokens, "Stranger")
	r := newRecipe(t, db, chef, "Computed Dish", "")
	premium := newRecipe(t, db, chef, "Computed Premium", "150")

	vars := map[string]any{"id": r.ID}
	gql(t, bob.token, `mutation($id:Int!){ insert_likes_one(object:{recipe_id:$id}){recipe_id} insert_bookmarks_one(object:{recipe_id:$id}){recipe_id}
		a: insert_comments_one(object:{recipe_id:$id,body:"one"}){id} b: insert_comments_one(object:{recipe_id:$id,body:"two"}){id} insert_ratings_one(object:{recipe_id:$id,rating:5}){rating} }`, vars).ok(t)

	const q = `query($id:Int!){ recipes_by_pk(id:$id){ like_count comment_count featured_image_url is_liked_by_me is_bookmarked_by_me my_rating is_unlocked } }`
	field := func(token string, id int) map[string]any {
		return obj(t, token, q, map[string]any{"id": id}, "recipes_by_pk")
	}

	pub := field("", r.ID)
	if pub["like_count"] != 1.0 || pub["comment_count"] != 2.0 {
		t.Fatalf("public counts: %v", pub)
	}
	if pub["featured_image_url"] != "https://res.cloudinary.com/demo/image/upload/v1/a.jpg" {
		t.Fatalf("thumbnail should be the cover photo: %v", pub["featured_image_url"])
	}
	if pub["is_liked_by_me"] != false || pub["is_bookmarked_by_me"] != false || pub["my_rating"] != nil {
		t.Fatalf("an anonymous visitor has no likes, bookmarks or ratings: %v", pub)
	}
	mine := field(bob.token, r.ID)
	if mine["is_liked_by_me"] != true || mine["is_bookmarked_by_me"] != true || mine["my_rating"] != 5.0 {
		t.Fatalf("bob's own state: %v", mine)
	}
	other := field(stranger.token, r.ID)
	if other["is_liked_by_me"] != false || other["is_bookmarked_by_me"] != false || other["my_rating"] != nil {
		t.Fatalf("one person's likes and ratings must not show up for another: %v", other)
	}

	// is_unlocked mirrors the content permissions: the UI can show a paywall from it.
	if field("", r.ID)["is_unlocked"] != true {
		t.Fatal("free recipes are unlocked for everyone")
	}
	unlocked := func(token string) any { return field(token, premium.ID)["is_unlocked"] }
	if unlocked("") != false || unlocked(stranger.token) != false {
		t.Fatal("a premium recipe is locked for visitors and non-buyers")
	}
	if unlocked(chef.token) != true {
		t.Fatal("a premium recipe is unlocked for its owner")
	}
	ref := "bp-cf-" + strings.ToLower(buyer.user.ID[:8])
	if err := db.InsertPendingPurchase(bg, domain.Purchase{UserID: buyer.user.ID, RecipeID: premium.ID, Amount: "150.00", TxRef: ref}); err != nil {
		t.Fatal(err)
	}
	if unlocked(buyer.token) != false {
		t.Fatal("a pending purchase must not unlock")
	}
	if _, err := db.SetPendingPurchaseStatus(bg, ref, domain.PurchaseSuccess); err != nil {
		t.Fatal(err)
	}
	if unlocked(buyer.token) != true || unlocked(stranger.token) != false {
		t.Fatal("a paid purchase unlocks it for the buyer only")
	}

	// Public profile: how many recipes a creator has published.
	profile := obj(t, "", `query($id:uuid!){ users_by_pk(id:$id){ name recipe_count } }`, map[string]any{"id": chef.user.ID}, "users_by_pk")
	if profile["recipe_count"] != 2.0 {
		t.Fatalf("creator recipe_count: %v", profile)
	}
	// ...and the computed fields do not widen what is exposed: still no email or password.
	gql(t, "", `query($id:uuid!){ users_by_pk(id:$id){ email } }`, map[string]any{"id": chef.user.ID}).denied(t, "reading an email")
}

// insertRecipe creates a recipe (with its photos) as the admin would, the way a recipe
// reaches the database now that clients write through Hasura directly.
func insertRecipe(t *testing.T, ownerID, title string, images []domain.RecipeImage) domain.Recipe {
	t.Helper()
	imgs := make([]map[string]any, 0, len(images))
	for _, im := range images {
		imgs = append(imgs, map[string]any{"image_url": im.URL, "is_featured": im.IsFeatured})
	}
	res := gql(t, "admin", `mutation($o: recipes_insert_input!) {
		insert_recipes_one(object: $o) { id recipe_images(order_by:{id:asc}) { id recipe_id image_url is_featured } }
	}`, map[string]any{"o": map[string]any{"user_id": ownerID, "title": title, "description": "d", "recipe_images": map[string]any{"data": imgs}}}).ok(t)
	var out struct {
		ID           int
		RecipeImages []struct {
			ID         int    `json:"id"`
			RecipeID   int    `json:"recipe_id"`
			URL        string `json:"image_url"`
			IsFeatured bool   `json:"is_featured"`
		} `json:"recipe_images"`
	}
	if err := json.Unmarshal(res.Data["insert_recipes_one"], &out); err != nil {
		t.Fatal(err)
	}
	r := domain.Recipe{ID: out.ID, OwnerID: ownerID, Title: title}
	for _, im := range out.RecipeImages {
		r.Images = append(r.Images, domain.RecipeImage{ID: im.ID, RecipeID: im.RecipeID, URL: im.URL, IsFeatured: im.IsFeatured})
	}
	return r
}

// The catalogue pages (categories, authors, ingredient filter) read these shapes as an anonymous visitor.
func TestCatalogueQueriesWorkForAnonymousVisitors(t *testing.T) {
	db, tokens := setup(t)
	chef := newPerson(t, db, tokens, "Chef")
	free := newRecipe(t, db, chef, "Catalogue Free", "")
	premium := newRecipe(t, db, chef, "Catalogue Premium", "150")
	gql(t, "admin", `mutation($a:Int!,$b:Int!){
		x: update_recipe_ingredients(where:{recipe_id:{_in:[$a,$b]}},_set:{name:"Quuxberry"}){affected_rows}
		y: update_recipes(where:{id:{_in:[$a,$b]}},_set:{category_id:1}){affected_rows}
	}`, map[string]any{"a": free.ID, "b": premium.ID}).ok(t)

	// Categories with counts, and the author/category fields every card shows.
	res := gql(t, "", `query{ categories(order_by:{name:asc}){ id name slug description recipes_aggregate{ aggregate{ count } } } }`, nil).ok(t)
	if res.rows(t, "categories") < 10 {
		t.Fatal("seeded categories must be listed")
	}
	res = gql(t, "", `query($id:Int!){ recipes_by_pk(id:$id){ author{ id name } category{ id name slug } } }`, map[string]any{"id": free.ID}).ok(t)
	if !strings.Contains(string(res.Data["recipes_by_pk"]), chef.user.ID) {
		t.Fatalf("author missing: %s", res.Data["recipes_by_pk"])
	}
	res = gql(t, "", `query($id:uuid!){ users_by_pk(id:$id){ id name recipe_count } }`, map[string]any{"id": chef.user.ID}).ok(t)
	if !strings.Contains(string(res.Data["users_by_pk"]), `"recipe_count":2`) {
		t.Fatalf("recipe_count: %s", res.Data["users_by_pk"])
	}

	// Ingredient filter: premium ingredients are hidden from visitors, so only the free recipe matches.
	res = gql(t, "", `query{ recipes(where:{recipe_ingredients:{name:{_ilike:"%quuxberry%"}}}){ title } }`, nil).ok(t)
	got := titles(t, res, "recipes")
	if len(got) != 1 || got[0] != "Catalogue Free" {
		t.Fatalf("anonymous ingredient filter = %v", got)
	}
	// Filtering by category and author.
	res = gql(t, "", `query($u:uuid!){ recipes(where:{category:{slug:{_eq:"breakfast"}}, user_id:{_eq:$u}}){ title } }`, map[string]any{"u": chef.user.ID}).ok(t)
	if res.rows(t, "recipes") != 2 {
		t.Fatalf("category+author filter: %s", res.Data["recipes"])
	}
}

// The recipe editor's two writes, exactly as the frontend sends them, as a signed-in user.
func TestRecipeEditorMutations(t *testing.T) {
	db, tokens := setup(t)
	chef := newPerson(t, db, tokens, "Chef")
	other := newPerson(t, db, tokens, "Other")

	create := `mutation($o: recipes_insert_input!){ insert_recipes_one(object:$o){ id title } }`
	res := gql(t, chef.token, create, map[string]any{"o": map[string]any{
		"title": "Editor Stew", "description": "d", "category_id": 1, "prep_minutes": 10, "cook_minutes": 20, "servings": 4, "difficulty": "easy", "price": nil,
		"recipe_ingredients": map[string]any{"data": []map[string]any{
			{"position": 1, "name": "Onion", "quantity": 2, "unit": nil, "note": nil},
			{"position": 2, "name": "Salt", "quantity": nil, "unit": nil, "note": "to taste"},
		}},
		"recipe_steps": map[string]any{"data": []map[string]any{{"position": 1, "instruction": "Chop", "duration_minutes": 5}}},
		"recipe_tags":  map[string]any{"data": []map[string]any{{"tag": "vegan"}}},
	}}).ok(t)
	var created struct{ ID int }
	if err := json.Unmarshal(res.Data["insert_recipes_one"], &created); err != nil || created.ID == 0 {
		t.Fatalf("create: %s %v", res.Data["insert_recipes_one"], err)
	}
	t.Cleanup(func() {
		gql(t, "admin", `mutation($id:Int!){delete_recipes_by_pk(id:$id){id}}`, map[string]any{"id": created.ID})
	})

	counts := func() string {
		r := gql(t, chef.token, `query($id:Int!){ recipes_by_pk(id:$id){ title servings recipe_ingredients(order_by:{position:asc}){name} recipe_steps{instruction} recipe_tags{tag} } }`, map[string]any{"id": created.ID}).ok(t)
		return string(r.Data["recipes_by_pk"])
	}
	if got := counts(); !strings.Contains(got, `"Onion"`) || !strings.Contains(got, `"Chop"`) || !strings.Contains(got, `"vegan"`) {
		t.Fatalf("nested rows missing: %s", got)
	}

	update := `mutation($id:Int!,$set:recipes_set_input!,$ingredients:[recipe_ingredients_insert_input!]!,$steps:[recipe_steps_insert_input!]!,$tags:[recipe_tags_insert_input!]!){
		update_recipes_by_pk(pk_columns:{id:$id}, _set:$set){ id }
		delete_recipe_ingredients(where:{recipe_id:{_eq:$id}}){ affected_rows }
		delete_recipe_steps(where:{recipe_id:{_eq:$id}}){ affected_rows }
		delete_recipe_tags(where:{recipe_id:{_eq:$id}}){ affected_rows }
		insert_recipe_ingredients(objects:$ingredients){ affected_rows }
		insert_recipe_steps(objects:$steps){ affected_rows }
		insert_recipe_tags(objects:$tags){ affected_rows }
	}`
	vars := func(id int, title string) map[string]any {
		return map[string]any{"id": id, "set": map[string]any{"title": title, "servings": 6},
			"ingredients": []map[string]any{{"recipe_id": id, "position": 1, "name": "Garlic", "quantity": 3}},
			"steps":       []map[string]any{{"recipe_id": id, "position": 1, "instruction": "Fry"}, {"recipe_id": id, "position": 2, "instruction": "Serve"}},
			"tags":        []map[string]any{{"recipe_id": id, "tag": "spicy"}}}
	}
	// A stranger cannot rewrite someone else's recipe, and nothing of it changes.
	gql(t, other.token, update, vars(created.ID, "Hijacked")).denied(t, "another user's update")
	if got := counts(); strings.Contains(got, "Hijacked") || !strings.Contains(got, `"Onion"`) {
		t.Fatalf("stranger changed the recipe: %s", got)
	}
	// The owner's update replaces fields and all three lists.
	gql(t, chef.token, update, vars(created.ID, "Edited Stew")).ok(t)
	got := counts()
	if !strings.Contains(got, "Edited Stew") || !strings.Contains(got, `"servings":6`) || strings.Contains(got, "Onion") || strings.Contains(got, "vegan") ||
		!strings.Contains(got, "Garlic") || !strings.Contains(got, "Serve") || !strings.Contains(got, "spicy") {
		t.Fatalf("after update: %s", got)
	}
}

// The social operations, exactly as the frontend sends them.
func TestSocialOperationsAsTheFrontendSendsThem(t *testing.T) {
	db, tokens := setup(t)
	chef := newPerson(t, db, tokens, "Chef")
	fan := newPerson(t, db, tokens, "Fan")
	r := newRecipe(t, db, chef, "Social Soup", "")
	vars := map[string]any{"recipeId": r.ID}

	// Liking and bookmarking twice is harmless; unliking an unliked recipe is harmless too.
	like := `mutation($recipeId:Int!){ insert_likes_one(object:{recipe_id:$recipeId}, on_conflict:{constraint:likes_pkey, update_columns:[]}){ recipe_id } }`
	mark := `mutation($recipeId:Int!){ insert_bookmarks_one(object:{recipe_id:$recipeId}, on_conflict:{constraint:bookmarks_pkey, update_columns:[]}){ recipe_id } }`
	gql(t, fan.token, like, vars).ok(t)
	gql(t, fan.token, like, vars).ok(t)
	gql(t, fan.token, mark, vars).ok(t)
	gql(t, fan.token, mark, vars).ok(t)
	gql(t, "", like, vars).denied(t, "anonymous like")

	state := `query($id:Int!){ recipes_by_pk(id:$id){ like_count comment_count is_liked_by_me is_bookmarked_by_me my_rating } }`
	read := func(token string) string {
		return string(gql(t, token, state, map[string]any{"id": r.ID}).ok(t).Data["recipes_by_pk"])
	}
	if got := read(fan.token); !strings.Contains(got, `"like_count":1`) || !strings.Contains(got, `"is_liked_by_me":true`) || !strings.Contains(got, `"is_bookmarked_by_me":true`) {
		t.Fatalf("fan sees: %s", got)
	}
	if got := read(""); !strings.Contains(got, `"like_count":1`) || !strings.Contains(got, `"is_liked_by_me":false`) || !strings.Contains(got, `"my_rating":null`) {
		t.Fatalf("anonymous sees: %s", got)
	}

	// Another user's delete cannot remove the fan's like; the fan's own delete does.
	unlike := `mutation($recipeId:Int!){ delete_likes(where:{recipe_id:{_eq:$recipeId}}){ affected_rows } }`
	if n := gql(t, chef.token, unlike, vars).ok(t).affected(t, "delete_likes"); n != 0 {
		t.Fatalf("a stranger deleted %d likes", n)
	}
	if n := gql(t, fan.token, unlike, vars).ok(t).affected(t, "delete_likes"); n != 1 {
		t.Fatalf("own unlike affected %d", n)
	}
	gql(t, fan.token, unlike, vars).ok(t) // already gone

	// Rating twice keeps one rating (the second replaces the first); the owner may not rate.
	rate := `mutation($recipeId:Int!,$rating:smallint!){ insert_ratings_one(object:{recipe_id:$recipeId, rating:$rating}, on_conflict:{constraint:ratings_pkey, update_columns:[rating]}){ rating } }`
	gql(t, fan.token, rate, map[string]any{"recipeId": r.ID, "rating": 5}).ok(t)
	gql(t, fan.token, rate, map[string]any{"recipeId": r.ID, "rating": 2}).ok(t)
	if got := read(fan.token); !strings.Contains(got, `"my_rating":2`) {
		t.Fatalf("rating not replaced: %s", got)
	}
	gql(t, chef.token, rate, map[string]any{"recipeId": r.ID, "rating": 5}).denied(t, "rating your own recipe")
	gql(t, fan.token, rate, map[string]any{"recipeId": r.ID, "rating": 6}).denied(t, "6 stars")

	// Comments: post, read with the author's name (also as a visitor), only the author deletes.
	add := `mutation($recipeId:Int!,$body:String!){ insert_comments_one(object:{recipe_id:$recipeId, body:$body}){ id body created_at user_id author{ id name } } }`
	res := gql(t, fan.token, add, map[string]any{"recipeId": r.ID, "body": "Lovely soup"}).ok(t)
	var c struct {
		ID     int
		Author struct{ Name string }
	}
	if err := json.Unmarshal(res.Data["insert_comments_one"], &c); err != nil || c.ID == 0 || c.Author.Name != "Fan" {
		t.Fatalf("comment: %s %v", res.Data["insert_comments_one"], err)
	}
	gql(t, fan.token, add, map[string]any{"recipeId": r.ID, "body": "   "}).denied(t, "blank comment")
	list := `query($recipeId:Int!){ comments(where:{recipe_id:{_eq:$recipeId}}, order_by:[{created_at:desc}], limit:100){ id body author{ name } } }`
	if n := gql(t, "", list, vars).ok(t).rows(t, "comments"); n != 1 {
		t.Fatalf("visitor sees %d comments", n)
	}
	del := `mutation($id:Int!){ delete_comments_by_pk(id:$id){ id } }`
	if got := string(gql(t, chef.token, del, map[string]any{"id": c.ID}).ok(t).Data["delete_comments_by_pk"]); got != "null" {
		t.Fatalf("a stranger deleted the comment: %s", got)
	}
	gql(t, fan.token, del, map[string]any{"id": c.ID}).ok(t)

	// My bookmarks, as ids and as full recipe summaries.
	ids := gql(t, fan.token, `query{ bookmarks(order_by:[{created_at:desc}]){ recipe_id } }`, nil).ok(t)
	if ids.rows(t, "bookmarks") != 1 {
		t.Fatalf("bookmarks: %s", ids.Data["bookmarks"])
	}
	full := gql(t, fan.token, `query{ bookmarks{ recipe{ id title author{ id name } category{ id } recipe_images{ id image_url is_featured } recipe_tags{ tag } } } }`, nil).ok(t)
	if !strings.Contains(string(full.Data["bookmarks"]), "Social Soup") {
		t.Fatalf("bookmarked recipes: %s", full.Data["bookmarks"])
	}
	if n := gql(t, chef.token, `query{ bookmarks{ recipe_id } }`, nil).ok(t).rows(t, "bookmarks"); n != 0 {
		t.Fatal("bookmarks are private to their owner")
	}
}
