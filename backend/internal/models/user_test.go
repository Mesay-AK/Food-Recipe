package models

import (
	"strings"
	"testing"
)

func TestValidateUser(t *testing.T) {
	ok := User{Name: "Abebe", Email: "a@b.co", Password: "longenough", Role: "user"}
	if err := ValidateUser(ok); err != nil {
		t.Fatal(err)
	}
	bad := map[string]User{
		"short name":     {Name: "ab", Email: "a@b.co", Password: "longenough", Role: "user"},
		"bad email":      {Name: "Abebe", Email: "nope", Password: "longenough", Role: "user"},
		"short pw":       {Name: "Abebe", Email: "a@b.co", Password: "short", Role: "user"},
		"pw over bcrypt": {Name: "Abebe", Email: "a@b.co", Password: strings.Repeat("x", 73), Role: "user"},
		"no role":        {Name: "Abebe", Email: "a@b.co", Password: "longenough"},
	}
	for name, u := range bad {
		if ValidateUser(u) == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Foo@Bar.COM "); got != "foo@bar.com" {
		t.Fatal(got)
	}
}
