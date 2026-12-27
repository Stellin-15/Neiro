package tests

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"testing"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
)

func TestNewToken(t *testing.T) {
	token, hash, err := auth.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != 32 {
		t.Errorf("want 32 bytes of base64url, got %d (%v)", len(raw), err)
	}
	want := sha256.Sum256([]byte(token))
	if !bytes.Equal(hash, want[:]) || !bytes.Equal(auth.HashToken(token), want[:]) {
		t.Error("hash must be the SHA-256 of the token string")
	}
	other, _, err := auth.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if other == token {
		t.Error("two tokens are the same")
	}
}
