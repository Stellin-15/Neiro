package tests

import (
	"errors"
	"strings"
	"testing"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
)

const goodPassword = "correct horse battery"

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name, password string
		want           error
	}{
		{"11 characters", strings.Repeat("a", 11), auth.ErrPasswordLength},
		{"12 characters", strings.Repeat("a", 12), nil},
		{"128 characters", strings.Repeat("a", 128), nil},
		{"129 characters", strings.Repeat("a", 129), auth.ErrPasswordLength},
		{"6 characters in 12 bytes", strings.Repeat("é", 6), auth.ErrPasswordLength},
	}
	for _, tc := range tests {
		if err := auth.ValidatePassword(tc.password); !errors.Is(err, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, err, tc.want)
		}
	}
}

func TestHashAndVerify(t *testing.T) {
	first, err := auth.HashPassword(goodPassword)
	if err != nil {
		t.Fatal(err)
	}
	second, err := auth.HashPassword(goodPassword)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(first, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Errorf("unexpected format: %s", first)
	}
	if first == second {
		t.Error("same password gave the same hash: the salt is not random")
	}
	if ok, err := auth.VerifyPassword(goodPassword, first); err != nil || !ok {
		t.Errorf("right password: got %v, %v", ok, err)
	}
	if ok, err := auth.VerifyPassword("wrong horse battery", first); err != nil || ok {
		t.Errorf("wrong password: got %v, %v", ok, err)
	}
}

func TestVerifyRefusesDamagedHashes(t *testing.T) {
	for name, encoded := range map[string]string{
		"empty":           "",
		"plain text":      goodPassword,
		"bad base64":      "$argon2id$v=19$m=19456,t=2,p=1$!!!$!!!",
		"zero parameters": "$argon2id$v=19$m=19456,t=0,p=0$c2FsdHNhbHQ$aGFzaGhhc2g",
		"empty key":       "$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHQ$",
		"other algorithm": "$argon2i$v=19$m=19456,t=2,p=1$c2FsdHNhbHQ$aGFzaGhhc2g",
		"huge memory":     "$argon2id$v=19$m=4000000000,t=2,p=1$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaA",
		"huge time":       "$argon2id$v=19$m=19456,t=4000000,p=1$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaA",
		"extra text":      "$argon2id$v=19$m=19456,t=2,p=1junk$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaA",
	} {
		ok, err := auth.VerifyPassword(goodPassword, encoded)
		if ok || !errors.Is(err, auth.ErrBadHash) {
			t.Errorf("%s: got %v, %v", name, ok, err)
		}
	}
}

func TestHashPasswordRefusesShortPassword(t *testing.T) {
	if _, err := auth.HashPassword("short"); !errors.Is(err, auth.ErrPasswordLength) {
		t.Errorf("got %v, want %v", err, auth.ErrPasswordLength)
	}
}
