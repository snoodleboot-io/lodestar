package credstore

import (
	"encoding/base64"
	"testing"
)

func TestSealOpenRoundTrip(t *testing.T) {
	t.Setenv("LODESTAR_CRED_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	sealed, err := Seal("ghp_secrettoken")
	if err != nil {
		t.Fatal(err)
	}
	if sealed == "ghp_secrettoken" {
		t.Fatal("token stored in plaintext")
	}
	out, err := Open(sealed)
	if err != nil || out != "ghp_secrettoken" {
		t.Fatalf("round trip failed: %q %v", out, err)
	}
}

func TestNoKeyFailsClosed(t *testing.T) {
	t.Setenv("LODESTAR_CRED_KEY", "")
	if _, err := Seal("x"); err != ErrNoKey {
		t.Fatalf("expected ErrNoKey, got %v", err)
	}
}
