package hasura

import (
	"context"
	"encoding/json"
	"errors"

	"food-recipe/internal/domain"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHasuraQuery(t *testing.T) {
	var gotSecret string
	var reply string
	status := 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSecret = r.Header.Get("x-hasura-admin-secret")
		w.WriteHeader(status)
		w.Write([]byte(reply))
	}))
	defer srv.Close()
	c := New(srv.URL, "adm")
	ctx := context.Background()

	reply = `{"data":{"users":[{"id":"1","name":"N","email":"e@x.co","password":"h","role":"user"}]}}`
	u, err := c.GetUserByEmail(ctx, "e@x.co")
	if err != nil || u.Email != "e@x.co" || gotSecret != "adm" {
		t.Fatalf("user=%+v err=%v secret=%q", u, err, gotSecret)
	}

	reply = `{"data":{"users":[]}}`
	if _, err := c.GetUserByEmail(ctx, "x"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("want domain.ErrUserNotFound, got %v", err)
	}

	reply = `{"errors":[{"message":"field not found"}]}`
	if _, err := c.GetUserByEmail(ctx, "x"); err == nil {
		t.Fatal("graphql errors must surface")
	}

	status, reply = 500, `{}`
	if err := c.query(ctx, "query{x}", nil, nil); err == nil {
		t.Fatal("non-200 must surface")
	}
}

func TestQueryHonoursContextCancellation(t *testing.T) {
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-block }))
	defer srv.Close()
	defer close(block)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	if err := New(srv.URL, "x").Ping(ctx); err == nil {
		t.Fatal("expected an error from a cancelled context")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("cancelled context did not abort the request")
	}
}

func TestFlexString(t *testing.T) {
	var v struct {
		A, B, C flexString
	}
	if err := json.Unmarshal([]byte(`{"A":"12.50","B":7,"C":null}`), &v); err != nil {
		t.Fatal(err)
	}
	if v.A != "12.50" || v.B != "7" || v.C != "" || v.B.int() != 7 {
		t.Fatalf("%+v", v)
	}
}
