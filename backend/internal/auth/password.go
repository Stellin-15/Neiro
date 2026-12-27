package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

// Length limits from docs/security.md, counted in characters, not bytes.
// There are deliberately no "one digit, one symbol" rules: length is what helps.
const (
	MinPasswordLength = 12
	MaxPasswordLength = 128
)

// Errors callers can check with errors.Is.
var (
	ErrPasswordLength = errors.New("password must be 12 to 128 characters")
	ErrBadHash        = errors.New("stored password hash is not valid")
)

// argonParams are the cost settings of one hash. They are written into every
// stored hash, so raising them later does not break existing passwords.
type argonParams struct {
	memory  uint32 // KiB
	time    uint32 // passes over the memory
	threads uint8
}

// Settings for new hashes (the OWASP minimum for argon2id).
var currentParams = argonParams{memory: 19 * 1024, time: 2, threads: 1}

const (
	saltLength = 16
	keyLength  = 32

	// Limits on what we accept from a stored hash. Without them a damaged or
	// planted row could make argon2 panic, or allocate gigabytes.
	maxMemory  = 256 * 1024
	maxTime    = 10
	maxThreads = 8
)

// Strict rejects encodings that decode to the same bytes in more than one way.
var b64 = base64.RawStdEncoding.Strict()

// ValidatePassword returns ErrPasswordLength if the password is too short or long.
// Use it when a password is chosen, never at login: if the rules change, people
// with older passwords must still be able to sign in.
func ValidatePassword(password string) error {
	n := utf8.RuneCountInString(password)
	if n < MinPasswordLength || n > MaxPasswordLength {
		return ErrPasswordLength
	}
	return nil
}

// HashPassword returns an argon2id hash with a new random salt, in this form:
// $argon2id$v=19$m=19456,t=2,p=1$<salt>$<key>  (base64 without padding)
//
// It validates first, so no caller can store a password that breaks the rules.
// Each call uses about 19 MiB, so callers serving requests must limit how many
// run at once.
func HashPassword(password string) (string, error) {
	if err := ValidatePassword(password); err != nil {
		return "", err
	}
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("make salt: %w", err)
	}
	return encodeHash(currentParams, salt, deriveKey(password, salt, currentParams, keyLength)), nil
}

// VerifyPassword reports whether password matches encoded. A wrong password is
// (false, nil), because it is a normal outcome; a damaged hash is ErrBadHash,
// because it means something is broken and should be logged.
func VerifyPassword(password, encoded string) (bool, error) {
	params, salt, want, err := decodeHash(encoded)
	if err != nil {
		return false, err
	}
	got := deriveKey(password, salt, params, uint32(len(want)))
	// Takes the same time wherever the first difference is.
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

func deriveKey(password string, salt []byte, p argonParams, length uint32) []byte {
	return argon2.IDKey([]byte(password), salt, p.time, p.memory, p.threads, length)
}

// encodeHash and decodeHash are the only two places that know the stored format.
func encodeHash(p argonParams, salt, key []byte) string {
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.memory, p.time, p.threads,
		b64.EncodeToString(salt), b64.EncodeToString(key))
}

func decodeHash(encoded string) (p argonParams, salt, key []byte, err error) {
	// The leading "$" makes the first part empty.
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return p, nil, nil, fmt.Errorf("%w: not an argon2id hash", ErrBadHash)
	}
	if parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return p, nil, nil, fmt.Errorf("%w: unsupported version", ErrBadHash)
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.memory, &p.time, &p.threads); err != nil {
		return p, nil, nil, fmt.Errorf("%w: unreadable settings", ErrBadHash)
	}
	// Sscanf ignores extra text at the end, so require the exact spelling.
	if parts[3] != fmt.Sprintf("m=%d,t=%d,p=%d", p.memory, p.time, p.threads) {
		return p, nil, nil, fmt.Errorf("%w: unreadable settings", ErrBadHash)
	}
	if p.time < 1 || p.time > maxTime || p.threads < 1 || p.threads > maxThreads ||
		p.memory < 8*uint32(p.threads) || p.memory > maxMemory {
		return p, nil, nil, fmt.Errorf("%w: settings out of range", ErrBadHash)
	}
	if salt, err = b64.DecodeString(parts[4]); err != nil || len(salt) < 8 || len(salt) > 64 {
		return p, nil, nil, fmt.Errorf("%w: bad salt", ErrBadHash)
	}
	if key, err = b64.DecodeString(parts[5]); err != nil || len(key) < 16 || len(key) > 64 {
		return p, nil, nil, fmt.Errorf("%w: bad key", ErrBadHash)
	}
	return p, salt, key, nil
}
