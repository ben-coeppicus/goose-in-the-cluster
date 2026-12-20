package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// newToken returns a cryptographically random bearer token (256 bits, URL-safe).
func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// hashToken returns the hex SHA-256 of a token. Only the hash is persisted;
// the raw token is shown once and kept in the client's OS keychain (FR-89).
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// HashToken exposes the token hashing for bootstrap (host key → stored hash).
func HashToken(token string) string { return hashToken(token) }

// NewJoinCode returns a short, human-friendly session code (FR-85).
func NewJoinCode() (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no I/O/0/1 ambiguity
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate join code: %w", err)
	}
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b), nil
}

// NewHostKey returns a random host key used when none is supplied at deploy.
func NewHostKey() (string, error) { return newToken() }

// newState returns a random OIDC state/nonce value.
func newState() (string, error) { return newToken() }
