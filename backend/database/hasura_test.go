package database

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"food-recipe/config"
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
	Configure(&config.Config{HasuraEndpoint: srv.URL, HasuraAdminSecret: "adm"})

	reply = `{"data":{"users":[{"id":"1","name":"N","email":"e@x.co","password":"h","role":"user"}]}}`
	u, err := GetUserByEmail("e@x.co")
	if err != nil || u.Email != "e@x.co" || gotSecret != "adm" {
		t.Fatalf("user=%+v err=%v secret=%q", u, err, gotSecret)
	}

	reply = `{"data":{"users":[]}}`
	if _, err := GetUserByEmail("x"); err != ErrUserNotFound {
		t.Fatalf("want ErrUserNotFound, got %v", err)
	}

	reply = `{"errors":[{"message":"field not found"}]}`
	if _, err := GetUserByEmail("x"); err == nil {
		t.Fatal("graphql errors must surface")
	}

	status, reply = 500, `{}`
	if err := hasuraQuery("query{x}", nil, nil); err == nil {
		t.Fatal("non-200 must surface")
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
