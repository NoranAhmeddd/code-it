package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

const verificationTokenBytes = 32

// GenerateVerificationToken creates a cryptographically random URL-safe token
// and its SHA-256 hex digest. Only the hash should be persisted in the database.
func GenerateVerificationToken() (rawToken string, tokenHash string, err error) {
	buf := make([]byte, verificationTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("generating verification token: %w", err)
	}

	rawToken = base64.RawURLEncoding.EncodeToString(buf)
	tokenHash = HashVerificationToken(rawToken)
	return rawToken, tokenHash, nil
}

// HashVerificationToken returns the lowercase SHA-256 hex digest of a raw verification token.
func HashVerificationToken(rawToken string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(rawToken)))
	return hex.EncodeToString(sum[:])
}
