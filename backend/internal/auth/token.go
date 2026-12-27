package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

// Tokens are used for web sessions, phones, invites and password resets.
// 32 random bytes is 256 bits: far too many possibilities to guess.
const tokenBytes = 32

// NewToken returns a random token to give to the client (32 bytes, base64url
// without padding, so it is safe in links, cookies and headers) and the hash to
// store. The token itself is never stored or logged.
func NewToken() (token string, hash []byte, err error) {
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, fmt.Errorf("make token: %w", err)
	}
	token = base64.RawURLEncoding.EncodeToString(raw)
	return token, HashToken(token), nil
}

// HashToken returns the SHA-256 of the token string, used to look it up.
//
// A fast hash with no salt is right here, unlike for passwords. A token is
// already random, so it cannot be guessed, and the same token must always give
// the same hash or we could not find its row. It also runs on every request.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
