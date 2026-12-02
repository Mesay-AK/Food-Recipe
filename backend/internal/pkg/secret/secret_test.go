package secret

import "testing"

func TestHash(t *testing.T) {
	if Hash("abc") == "abc" || Hash("abc") != Hash("abc") || Hash("abc") == Hash("abd") {
		t.Fatal("Hash misbehaves")
	}
}

func TestRandomValuesAreUnique(t *testing.T) {
	a, _ := RandomHex(16)
	b, _ := RandomHex(16)
	if len(a) != 32 || a == b {
		t.Fatal("RandomHex misbehaves")
	}
	r1, _ := NewURLToken()
	r2, _ := NewURLToken()
	if len(r1) < 40 || r1 == r2 {
		t.Fatal("NewURLToken misbehaves")
	}
}
