package domain

import "testing"

func TestHashVerifyRoundTrip(t *testing.T) {
	hash, err := HashPassword("suzuki-2026")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword("suzuki-2026", hash) {
		t.Fatal("expected valid password")
	}
	if VerifyPassword("wrong", hash) {
		t.Fatal("expected invalid password")
	}
}

func TestVerifyMalformedHash(t *testing.T) {
	if VerifyPassword("x", "not-a-hash") {
		t.Fatal("expected false for malformed hash")
	}
}
