//go:build integration

package app_test

// End-to-end tests of the Hasura <-> Go integration: Hasura (running in Docker, built from
// hasura/migrations and hasura/metadata) calls the real Go handlers for actions, event
// triggers and scheduled triggers. Only the outside world is faked: mail, Cloudinary and Chapa.
//
// Run with `make test-integration`, which starts Hasura and sets the variables below.

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"food-recipe/internal/domain"
	"food-recipe/internal/infrastructure/chapa"
	"food-recipe/internal/infrastructure/hasura"
	"food-recipe/internal/infrastructure/jwt"
	"food-recipe/internal/service/auth"
	"food-recipe/internal/service/notification"
	"food-recipe/internal/service/payment"
	"food-recipe/internal/service/recipe"
	"food-recipe/internal/testutil"
	"food-recipe/internal/transport/rest"

	"golang.org/x/crypto/bcrypt"
)

var (
	endpoint  = os.Getenv("HASURA_TEST_ENDPOINT")
	adminKey  = os.Getenv("HASURA_TEST_ADMIN_SECRET")
	jwtSecret = os.Getenv("HASURA_TEST_JWT_SECRET")
	hookKey   = os.Getenv("HASURA_TEST_WEBHOOK_SECRET")
	port      = os.Getenv("HASURA_TEST_ACTIONS_PORT")
	bindAddr  = os.Getenv("HASURA_TEST_ACTIONS_BIND")
	// How Hasura itself addresses this test server (a container name on the shared network).
	hookBase = os.Getenv("HASURA_TEST_ACTIONS_BASE")
)

// ---- the Go side: one server for the whole run, a fresh router per test ----

var (
	serveOnce sync.Once
	current   atomic.Pointer[http.Handler]
)

func serve(t *testing.T) {
	t.Helper()
	serveOnce.Do(func() {
		// The Docker bridge address of this machine: reachable from containers (Hasura), but not
		// from the rest of the network.
		ln, err := net.Listen("tcp", net.JoinHostPort(bindAddr, port))
		if err != nil {
			t.Fatal(err)
		}
		srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if h := current.Load(); h != nil {
				(*h).ServeHTTP(w, r)
				return
			}
			http.Error(w, "no handler", http.StatusServiceUnavailable)
		}))
		srv.Listener.Close()
		srv.Listener = ln
		srv.Start() // lives until the test binary exits
	})
}

type stack struct {
	db      *hasura.Client
	tokens  *jwt.Manager
	mail    *testutil.FakeMailer
	objects *testutil.FakeObjects
	chapa   *fakeChapa
}

// fakeChapa answers initialize and verify like the payment provider would.
type fakeChapa struct {
	srv    *httptest.Server
	mu     sync.Mutex
	amount string
}

func newStack(t *testing.T) *stack {
	t.Helper()
	if endpoint == "" || adminKey == "" || jwtSecret == "" || hookKey == "" || port == "" || bindAddr == "" || hookBase == "" {
		t.Skip("run through `make test-integration`")
	}
	serve(t)

	fc := &fakeChapa{}
	fc.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fc.mu.Lock()
		defer fc.mu.Unlock()
		switch {
		case r.URL.Path == "/transaction/initialize":
			var body map[string]any
			json.NewDecoder(r.Body).Decode(&body)
			fc.amount = fmt.Sprint(body["amount"])
			json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": map[string]string{"checkout_url": "https://chapa.test/pay/" + fmt.Sprint(body["tx_ref"])}})
		case strings.HasPrefix(r.URL.Path, "/transaction/verify/"):
			json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": map[string]any{"status": "success", "amount": fc.amount, "currency": "ETB"}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(fc.srv.Close)

	db := hasura.New(endpoint, adminKey)
	tokens, err := jwt.NewManager(jwtSecret, strings.Repeat("r", 32))
	if err != nil {
		t.Fatal(err)
	}
	mail, objects := &testutil.FakeMailer{}, testutil.NewFakeObjects()
	authSvc, err := auth.NewService(db, tokens, mail, auth.WithBcryptCost(bcrypt.MinCost))
	if err != nil {
		t.Fatal(err)
	}
	router, err := rest.NewRouter(rest.Options{
		HasuraWebhookSecret: hookKey,
		// Hasura is the only caller; it runs on a private (Docker) network.
		TrustedProxies: []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"},
	}, rest.Deps{
		Auth:          authSvc,
		Payments:      payment.NewService(db, chapa.New(chapa.Config{SecretKey: "sk", WebhookSecret: "w", BaseURL: fc.srv.URL}), payment.Config{ReturnURL: "https://x.test/return"}),
		Recipes:       recipe.NewService(db, objects),
		Notifications: notification.NewService(mail, db),
		Ready:         db,
	})
	if err != nil {
		t.Fatal(err)
	}
	h := http.Handler(router)
	current.Store(&h)
	return &stack{db: db, tokens: tokens, mail: mail, objects: objects, chapa: fc}
}

// ---- GraphQL against Hasura ----

type gqlError struct {
	Message    string
	Extensions map[string]any
}

type gqlResponse struct {
	Data    map[string]json.RawMessage
	Errors  []gqlError
	Header  http.Header
	Cookies []*http.Cookie
}

func call(t *testing.T, token, cookie, query string, vars map[string]any) gqlResponse {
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
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out gqlResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("not JSON (%d): %.300s", resp.StatusCode, raw)
	}
	out.Header, out.Cookies = resp.Header, resp.Cookies()
	return out
}

func (r gqlResponse) ok(t *testing.T) gqlResponse {
	t.Helper()
	if len(r.Errors) > 0 {
		t.Fatalf("unexpected GraphQL error: %s %v", r.Errors[0].Message, r.Errors[0].Extensions)
	}
	return r
}

// fails asserts a GraphQL error whose extensions.code is `code` (what clients branch on).
func (r gqlResponse) fails(t *testing.T, code string) gqlError {
	t.Helper()
	if len(r.Errors) == 0 {
		t.Fatalf("expected a %q error, got data %v", code, r.Data)
	}
	if got := r.Errors[0].Extensions["code"]; got != code {
		t.Fatalf("error code %v (%q), want %q", got, r.Errors[0].Message, code)
	}
	return r.Errors[0]
}

func (r gqlResponse) into(t *testing.T, field string, v any) {
	t.Helper()
	if err := json.Unmarshal(r.Data[field], v); err != nil {
		t.Fatalf("%s: %v (%s)", field, err, r.Data[field])
	}
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(40 * time.Second) // Hasura polls its event queue about once a second
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// ---- helpers ----

var jpeg = append([]byte("\xff\xd8\xff\xe0"), bytes.Repeat([]byte{0}, 256)...)

func b64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

type member struct{ id, email, token, cookie string }

// signUp registers and logs in through Hasura, exactly like the web app does.
func signUp(t *testing.T, s *stack, name string) member {
	t.Helper()
	suffix := fmt.Sprint(time.Now().UnixNano() % 1e9)
	email := strings.ToLower(name) + suffix + "@test.co"
	call(t, "", "", `mutation($n:String!,$e:String!){ register(name:$n, email:$e, password:"correct-horse"){ message } }`, map[string]any{"n": name, "e": email}).ok(t)
	res := call(t, "", "", `mutation($e:String!){ login(email:$e, password:"correct-horse"){ access_token } }`, map[string]any{"e": email}).ok(t)
	var out struct {
		Token string `json:"access_token"`
	}
	res.into(t, "login", &out)
	u, err := s.db.GetUserByEmail(bg(), email)
	if err != nil {
		t.Fatal(err)
	}
	m := member{id: u.ID, email: email, token: out.Token}
	for _, c := range res.Cookies {
		if c.Name == "refresh_token" {
			m.cookie = c.Name + "=" + c.Value
		}
	}
	t.Cleanup(func() {
		call(t, "admin", "", `mutation($u:uuid!){ delete_purchases(where:{user_id:{_eq:$u}}){affected_rows} delete_recipes(where:{user_id:{_eq:$u}}){affected_rows} delete_users(where:{id:{_eq:$u}}){affected_rows} }`, map[string]any{"u": u.ID})
	})
	return m
}

func bg() context.Context { return context.Background() }

// =====================================================================================
// Actions: GraphQL mutations that Hasura forwards to Go
// =====================================================================================

func TestActions_AccountsThroughHasura(t *testing.T) {
	s := newStack(t)
	suffix := fmt.Sprint(time.Now().UnixNano() % 1e9)
	email := "acct" + suffix + "@test.co"
	t.Cleanup(func() {
		call(t, "admin", "", `mutation($e:String!){ delete_users(where:{email:{_eq:$e}}){affected_rows} }`, map[string]any{"e": email})
	})

	// Anyone can register; the second attempt is a typed error, not a crash.
	call(t, "", "", `mutation($e:String!){ register(name:"Abebe K", email:$e, password:"correct-horse"){ message } }`, map[string]any{"e": email}).ok(t)
	call(t, "", "", `mutation($e:String!){ register(name:"Other", email:$e, password:"correct-horse"){ message } }`, map[string]any{"e": email}).fails(t, "email_taken")
	call(t, "", "", `mutation{ register(name:"Abe", email:"x@y.co", password:"short"){ message } }`, nil).fails(t, "invalid_input")

	// Login: wrong password and unknown user look the same.
	wrong := call(t, "", "", `mutation($e:String!){ login(email:$e, password:"wrong-password"){ access_token } }`, map[string]any{"e": email}).fails(t, "invalid_credentials")
	unknown := call(t, "", "", `mutation{ login(email:"nobody@test.co", password:"wrong-password"){ access_token } }`, nil).fails(t, "invalid_credentials")
	if wrong.Message != unknown.Message {
		t.Fatalf("the two failures must be indistinguishable: %q vs %q", wrong.Message, unknown.Message)
	}

	res := call(t, "", "", `mutation($e:String!){ login(email:$e, password:"correct-horse"){ access_token } }`, map[string]any{"e": email}).ok(t)
	var login struct {
		Token string `json:"access_token"`
	}
	res.into(t, "login", &login)
	if login.Token == "" {
		t.Fatal("no access token")
	}

	// Hasura forwards the handler's Set-Cookie, so the refresh token reaches the browser as an
	// HttpOnly cookie and never appears in the GraphQL response.
	var cookie *http.Cookie
	for _, c := range res.Cookies {
		if c.Name == "refresh_token" {
			cookie = c
		}
	}
	if cookie == nil || !cookie.HttpOnly || !cookie.Secure || cookie.Value == "" {
		t.Fatalf("refresh cookie missing or weak: %+v (headers %v)", cookie, res.Header)
	}
	if strings.Contains(string(res.Data["login"]), cookie.Value) {
		t.Fatal("refresh token leaked into the GraphQL response")
	}

	// The Go-issued token is accepted by Hasura for ordinary queries and mutations.
	me := call(t, login.Token, "", `{ recipes(limit:1){ id } categories{ id } }`, nil).ok(t)
	_ = me
	made := call(t, login.Token, "", `mutation { insert_recipes_one(object:{title:"Made through GraphQL", prep_minutes:5, cook_minutes:10}){ id total_minutes } }`, nil).ok(t)
	var recipeOut struct {
		TotalMinutes int `json:"total_minutes"`
	}
	made.into(t, "insert_recipes_one", &recipeOut)
	if recipeOut.TotalMinutes != 15 {
		t.Fatalf("%s", made.Data["insert_recipes_one"])
	}

	// Refresh: the cookie comes back to Go through Hasura, and is rotated.
	old := "refresh_token=" + cookie.Value
	rotated := call(t, "", old, `mutation{ refresh_token{ access_token } }`, nil).ok(t)
	var next *http.Cookie
	for _, c := range rotated.Cookies {
		if c.Name == "refresh_token" {
			next = c
		}
	}
	if next == nil || next.Value == cookie.Value {
		t.Fatalf("refresh did not rotate the cookie: %+v", rotated.Cookies)
	}
	// Replaying the old one is treated as theft and revokes the new session too.
	call(t, "", old, `mutation{ refresh_token{ access_token } }`, nil).fails(t, "invalid_refresh_token")
	call(t, "", "refresh_token="+next.Value, `mutation{ refresh_token{ access_token } }`, nil).fails(t, "invalid_refresh_token")
	call(t, "", "", `mutation{ refresh_token{ access_token } }`, nil).fails(t, "invalid_refresh_token")

	// Logout clears the session.
	again := call(t, "", "", `mutation($e:String!){ login(email:$e, password:"correct-horse"){ access_token } }`, map[string]any{"e": email}).ok(t)
	var c2 string
	for _, c := range again.Cookies {
		if c.Name == "refresh_token" {
			c2 = "refresh_token=" + c.Value
		}
	}
	call(t, "", c2, `mutation{ logout{ message } }`, nil).ok(t)
	call(t, "", c2, `mutation{ refresh_token{ access_token } }`, nil).fails(t, "invalid_refresh_token")

	// Password reset through Hasura.
	call(t, "", "", `mutation($e:String!){ forgot_password(email:$e){ message } }`, map[string]any{"e": email}).ok(t)
	eventually(t, "reset email", func() bool { return len(s.mail.Resets()) == 1 })
	token := s.mail.Resets()[0].Token
	call(t, "", "", `mutation($t:String!){ reset_password(token:$t, password:"short"){ message } }`, map[string]any{"t": token}).fails(t, "invalid_input")
	call(t, "", "", `mutation($t:String!){ reset_password(token:$t, password:"brand-new-password"){ message } }`, map[string]any{"t": token}).ok(t)
	call(t, "", "", `mutation($t:String!){ reset_password(token:$t, password:"another-password"){ message } }`, map[string]any{"t": token}).fails(t, "invalid_reset_token")
	call(t, "", "", `mutation($e:String!){ login(email:$e, password:"brand-new-password"){ access_token } }`, map[string]any{"e": email}).ok(t)
}

func TestActions_UploadAndDeletePhotosThroughHasura(t *testing.T) {
	s := newStack(t)
	owner := signUp(t, s, "Owner")
	other := signUp(t, s, "Other")

	r := call(t, owner.token, "", `mutation { insert_recipes_one(object:{title:"Photo Stew"}){ id } }`, nil).ok(t)
	var rec struct{ ID int }
	r.into(t, "insert_recipes_one", &rec)

	const upload = `mutation($r:Int!,$b:String!){ upload_recipe_image(recipe_id:$r, filename:"photo.jpg", content_base64:$b){ id recipe_id image_url is_featured } }`
	type img struct {
		ID         int    `json:"id"`
		RecipeID   int    `json:"recipe_id"`
		URL        string `json:"image_url"`
		IsFeatured bool   `json:"is_featured"`
	}
	up := func(token string, b []byte) gqlResponse {
		return call(t, token, "", upload, map[string]any{"r": rec.ID, "b": b64(b)})
	}

	var first, second img
	up(owner.token, jpeg).ok(t).into(t, "upload_recipe_image", &first)
	up(owner.token, jpeg).ok(t).into(t, "upload_recipe_image", &second)
	if !first.IsFeatured || second.IsFeatured || first.RecipeID != rec.ID || !strings.HasPrefix(first.URL, "https://") {
		t.Fatalf("first=%+v second=%+v", first, second)
	}
	count := func() int {
		res := call(t, "admin", "", `query($r:Int!){ recipe_images_aggregate(where:{recipe_id:{_eq:$r}}){ aggregate{ count } } }`, map[string]any{"r": rec.ID}).ok(t)
		var agg struct{ Aggregate struct{ Count int } }
		res.into(t, "recipe_images_aggregate", &agg)
		return agg.Aggregate.Count
	}
	if count() != 2 || s.objects.Count() != 2 {
		t.Fatalf("rows=%d objects=%d", count(), s.objects.Count())
	}

	// A near-limit photo makes it through Hasura (the request is ~7 MB of base64 text); a photo over
	// the limit is refused with a typed error and leaves nothing behind.
	big := append(append([]byte{}, jpeg...), bytes.Repeat([]byte{1}, 5*1024*1024-len(jpeg)-100)...)
	up(owner.token, big).ok(t)
	tooBig := append(append([]byte{}, jpeg...), bytes.Repeat([]byte{1}, 5*1024*1024)...)
	up(owner.token, tooBig).fails(t, "invalid_image")
	up(owner.token, []byte("<html><script>alert(1)</script></html>")).fails(t, "invalid_image")
	if count() != 3 || s.objects.Count() != 3 {
		t.Fatalf("rejected uploads left data behind: rows=%d objects=%d", count(), s.objects.Count())
	}

	// Permissions: anonymous callers are stopped by Hasura itself; other users by the service.
	if res := up("", jpeg); len(res.Errors) == 0 {
		t.Fatal("anonymous upload must be refused")
	}
	up(other.token, jpeg).fails(t, "forbidden")

	// The owner may pick the cover directly (database trigger keeps exactly one); others cannot.
	pick := `mutation($i:Int!){ update_recipe_images_by_pk(pk_columns:{id:$i}, _set:{is_featured:true}){ id } }`
	// A stranger's change matches no row (permission filters hide the row rather than raising an error).
	if res := call(t, other.token, "", pick, map[string]any{"i": second.ID}); string(res.Data["update_recipe_images_by_pk"]) != "null" {
		t.Fatalf("a stranger changed someone else's cover: %v %v", res.Data, res.Errors)
	}
	call(t, owner.token, "", pick, map[string]any{"i": second.ID}).ok(t)
	res := call(t, "admin", "", `query($r:Int!){ recipe_images(where:{recipe_id:{_eq:$r}, is_featured:{_eq:true}}){ id } }`, map[string]any{"r": rec.ID}).ok(t)
	var cover []img
	res.into(t, "recipe_images", &cover)
	if len(cover) != 1 || cover[0].ID != second.ID {
		t.Fatalf("cover: %+v", cover)
	}

	// Deleting removes the row and the stored file.
	del := `mutation($r:Int!,$i:Int!){ delete_recipe_image(recipe_id:$r, image_id:$i){ message } }`
	call(t, other.token, "", del, map[string]any{"r": rec.ID, "i": first.ID}).fails(t, "forbidden")
	call(t, owner.token, "", del, map[string]any{"r": rec.ID, "i": first.ID}).ok(t)
	if count() != 2 || s.objects.Count() != 2 {
		t.Fatalf("after delete rows=%d objects=%d", count(), s.objects.Count())
	}

	// Deleting the recipe removes the row (and its photos' rows) and the stored files.
	delRecipe := `mutation($r:Int!){ delete_recipe(recipe_id:$r){ message } }`
	call(t, other.token, "", delRecipe, map[string]any{"r": rec.ID}).fails(t, "forbidden")
	call(t, owner.token, "", delRecipe, map[string]any{"r": rec.ID}).ok(t)
	gone := call(t, "admin", "", `query($r:Int!){ recipes_by_pk(id:$r){ id } }`, map[string]any{"r": rec.ID}).ok(t)
	if string(gone.Data["recipes_by_pk"]) != "null" || count() != 0 || s.objects.Count() != 0 {
		t.Fatalf("after recipe delete: %s rows=%d objects=%d", gone.Data["recipes_by_pk"], count(), s.objects.Count())
	}
	call(t, owner.token, "", delRecipe, map[string]any{"r": rec.ID}).fails(t, "not_found")
}

func TestActions_BuyingARecipeThroughHasura(t *testing.T) {
	s := newStack(t)
	chef := signUp(t, s, "Chef")
	buyer := signUp(t, s, "Buyer")

	r := insertRecipe(t, chef.id, "Premium Dish", []domain.RecipeImage{{URL: "https://res.cloudinary.com/d/image/upload/v1/a.jpg", IsFeatured: true}})
	call(t, "admin", "", `mutation($id:Int!){ update_recipes_by_pk(pk_columns:{id:$id}, _set:{price:"150"}){ id } insert_recipe_steps_one(object:{recipe_id:$id, position:1, instruction:"Secret method"}){ id } }`, map[string]any{"id": r.ID}).ok(t)

	readSteps := func(token string) int {
		res := call(t, token, "", `query($id:Int!){ recipe_steps(where:{recipe_id:{_eq:$id}}){ id } recipes_by_pk(id:$id){ is_unlocked } }`, map[string]any{"id": r.ID}).ok(t)
		var steps []struct{}
		res.into(t, "recipe_steps", &steps)
		return len(steps)
	}
	if readSteps(buyer.token) != 0 {
		t.Fatal("the method of a premium recipe must be hidden before buying")
	}

	const initiate = `mutation($r:Int!){ initiate_payment(recipe_id:$r){ checkout_url tx_ref } }`
	vars := map[string]any{"r": r.ID}

	// Anonymous callers never reach Go: the action does not exist for their role.
	if res := call(t, "", "", initiate, vars); len(res.Errors) == 0 {
		t.Fatal("anonymous initiate_payment must be refused")
	}
	call(t, chef.token, "", initiate, vars).fails(t, "own_recipe")

	var started struct {
		CheckoutURL string `json:"checkout_url"`
		TxRef       string `json:"tx_ref"`
	}
	call(t, buyer.token, "", initiate, vars).ok(t).into(t, "initiate_payment", &started)
	if !strings.HasPrefix(started.TxRef, "bp-") || started.CheckoutURL != "https://chapa.test/pay/"+started.TxRef {
		t.Fatalf("%+v", started)
	}

	// Verifying someone else's purchase looks like it does not exist.
	const verify = `mutation($t:String!){ verify_payment(tx_ref:$t){ status } }`
	call(t, chef.token, "", verify, map[string]any{"t": started.TxRef}).fails(t, "not_found")

	if readSteps(buyer.token) != 0 {
		t.Fatal("a pending purchase must not unlock the recipe")
	}
	var status struct{ Status string }
	call(t, buyer.token, "", verify, map[string]any{"t": started.TxRef}).ok(t).into(t, "verify_payment", &status)
	if status.Status != "success" {
		t.Fatalf("%+v", status)
	}
	if readSteps(buyer.token) != 1 {
		t.Fatal("a confirmed purchase must unlock the method for the buyer")
	}
	call(t, buyer.token, "", initiate, vars).fails(t, "already_purchased")

	// Becoming "success" is an event: the buyer gets one confirmation email.
	eventually(t, "purchase email", func() bool {
		for _, m := range s.mail.Messages() {
			if m.To == buyer.email && strings.Contains(m.Subject, "Purchase") {
				return true
			}
		}
		return false
	})
}

// =====================================================================================
// Events: Hasura calls Go when rows change
// =====================================================================================

func TestEvents_WelcomeEmailOnRegistration(t *testing.T) {
	s := newStack(t)
	member := signUp(t, s, "Newcomer") // registration inserts a users row, which fires the trigger

	eventually(t, "welcome email", func() bool {
		for _, m := range s.mail.Messages() {
			if m.To == member.email && strings.Contains(m.Subject, "Welcome") && strings.Contains(m.Body, "Newcomer") {
				return true
			}
		}
		return false
	})
	// The event payload names only id, name and email: never the password hash.
	for _, m := range s.mail.Messages() {
		if strings.Contains(m.Body, "$2a$") {
			t.Fatal("a password hash reached an email")
		}
	}
}

func TestEvents_PurchaseEmailOnlyWhenPaymentSucceeds(t *testing.T) {
	s := newStack(t)
	chef := signUp(t, s, "Chef")
	buyer := signUp(t, s, "Buyer")
	r := insertRecipe(t, chef.id, "Event Dish", nil)
	call(t, "admin", "", `mutation($id:Int!){ update_recipes_by_pk(pk_columns:{id:$id}, _set:{price:"99"}){ id } }`, map[string]any{"id": r.ID}).ok(t)
	boughtMail := func() int {
		n := 0
		for _, m := range s.mail.Messages() {
			if m.To == buyer.email && strings.Contains(m.Subject, "Purchase") {
				n++
			}
		}
		return n
	}

	// A failed payment sends nothing; give Hasura time to deliver (and Go to ignore) the event.
	if err := s.db.InsertPendingPurchase(bg(), domain.Purchase{UserID: buyer.id, RecipeID: r.ID, Amount: "99.00", TxRef: "bp-ev-fail-" + buyer.id[:8]}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.SetPendingPurchaseStatus(bg(), "bp-ev-fail-"+buyer.id[:8], domain.PurchaseFailed); err != nil {
		t.Fatal(err)
	}
	time.Sleep(4 * time.Second)
	if boughtMail() != 0 {
		t.Fatal("a failed payment must not send a thank-you")
	}

	ref := "bp-ev-ok-" + buyer.id[:8]
	if err := s.db.InsertPendingPurchase(bg(), domain.Purchase{UserID: buyer.id, RecipeID: r.ID, Amount: "99.00", TxRef: ref}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.SetPendingPurchaseStatus(bg(), ref, domain.PurchaseSuccess); err != nil {
		t.Fatal(err)
	}
	eventually(t, "purchase email", func() bool { return boughtMail() == 1 })

	// Touching the row again (status unchanged) must not email twice.
	call(t, "admin", "", `mutation($r:String!){ update_purchases(where:{tx_ref:{_eq:$r}}, _set:{status:"success"}){ affected_rows } }`, map[string]any{"r": ref}).ok(t)
	time.Sleep(4 * time.Second)
	if boughtMail() != 1 {
		t.Fatalf("expected exactly one confirmation email, got %d", boughtMail())
	}
}

func TestScheduledTrigger_CleansUpExpiredTokens(t *testing.T) {
	s := newStack(t)
	u := signUp(t, s, "Sleeper")
	hash := "expired-" + u.id[:8]
	if err := s.db.StoreRefreshToken(bg(), u.id, hash, time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	left := func() int {
		res := call(t, "admin", "", `query($t:String!){ refresh_tokens(where:{token:{_eq:$t}}){ id } }`, map[string]any{"t": hash}).ok(t)
		var rows []struct{}
		res.into(t, "refresh_tokens", &rows)
		return len(rows)
	}
	if left() != 1 {
		t.Fatal("setup: the expired token should exist")
	}

	// The hourly cron trigger is defined in metadata; fire the same webhook once, now, the way
	// Hasura would, with the same header the metadata configures.
	meta := metadata(t, "export_metadata")
	if !strings.Contains(meta, "cleanup_expired_tokens") {
		t.Fatalf("the cron trigger is not in the metadata")
	}
	body, _ := json.Marshal(map[string]any{"type": "create_scheduled_event", "args": map[string]any{
		"webhook":     hookBase + "/api/v1/webhooks/hasura/cleanup-expired-tokens",
		"schedule_at": time.Now().Add(time.Second).UTC().Format(time.RFC3339),
		"payload":     map[string]any{},
		"headers":     []map[string]string{{"name": "X-Webhook-Secret", "value": hookKey}},
	}})
	req, _ := http.NewRequest(http.MethodPost, strings.Replace(endpoint, "/v1/graphql", "/v1/query", 1), bytes.NewReader(body))
	req.Header.Set("x-hasura-admin-secret", adminKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("scheduling the event: %v %v", err, resp)
	}
	resp.Body.Close()

	eventually(t, "the expired token to be deleted", func() bool { return left() == 0 })
}

// metadata returns Hasura's metadata as text.
func metadata(t *testing.T, typ string) string {
	t.Helper()
	payload := map[string]any{"type": typ, "args": map[string]any{}}
	if typ == "export_metadata" {
		payload["version"] = 2
	}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest(http.MethodPost, strings.Replace(endpoint, "/v1/graphql", "/v1/metadata", 1), bytes.NewReader(body))
	req.Header.Set("x-hasura-admin-secret", adminKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return string(raw)
}

func TestMetadata_IsConsistentAndDeclaresEverythingWeRely(t *testing.T) {
	newStack(t) // skips when not configured
	if got := metadata(t, "get_inconsistent_metadata"); !strings.Contains(got, `"is_consistent":true`) && !strings.Contains(got, `"is_consistent" : true`) {
		t.Fatalf("inconsistent metadata: %s", got)
	}
	meta := metadata(t, "export_metadata")
	for _, want := range []string{
		"login", "register", "refresh_token", "logout", "forgot_password", "reset_password",
		"upload_recipe_image", "delete_recipe_image", "delete_recipe", "initiate_payment", "verify_payment", // actions
		"user_registered", "purchase_status_changed", // event triggers
		"cleanup_expired_tokens", // cron trigger
	} {
		if !strings.Contains(meta, want) {
			t.Errorf("metadata does not declare %q", want)
		}
	}
}

// insertRecipe creates a recipe (with its photos) as the admin would, the way a recipe
// reaches the database now that clients write through Hasura directly.
func insertRecipe(t *testing.T, ownerID, title string, images []domain.RecipeImage) domain.Recipe {
	t.Helper()
	imgs := make([]map[string]any, 0, len(images))
	for _, im := range images {
		imgs = append(imgs, map[string]any{"image_url": im.URL, "is_featured": im.IsFeatured})
	}
	res := call(t, "admin", "", `mutation($o: recipes_insert_input!) {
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

// The frontend's server tells Hasura who the client is in X-Forwarded-For, and Hasura passes the
// header to our handlers. Login attempts must be limited per client, not per Hasura: otherwise
// one person's failed logins would lock everyone out, and an attacker could not be told apart.
func TestActions_LoginLimitIsPerClientThroughHasura(t *testing.T) {
	newStack(t)
	login := func(client string) gqlResponse {
		body, _ := json.Marshal(map[string]any{"query": `mutation{ login(email:"nobody@test.co", password:"wrong-password-1"){ access_token } }`})
		req, _ := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", client)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out gqlResponse
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	attacker := "203.0.113.50"
	limited := false
	for i := 0; i < 12 && !limited; i++ {
		res := login(attacker)
		if len(res.Errors) > 0 && res.Errors[0].Extensions["code"] == "too_many_requests" {
			limited = true
		}
	}
	if !limited {
		t.Fatal("repeated failed logins from one client were never limited")
	}
	// Somebody else is unaffected: they get an ordinary wrong-password answer, not a lockout.
	other := login("203.0.113.51")
	if len(other.Errors) == 0 || other.Errors[0].Extensions["code"] != "invalid_credentials" {
		t.Fatalf("a different client was affected by the attacker's attempts: %+v", other.Errors)
	}
}
