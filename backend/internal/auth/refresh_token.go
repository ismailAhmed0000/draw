package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// GenerateRefreshToken returns a high-entropy opaque token (raw, given to
// the client exactly once) and its sha256 hash (what's persisted).
// Refresh tokens are random, not user-chosen, so a fast deterministic hash
// is appropriate here — unlike passwords, there's no brute-force risk to
// mitigate with slow hashing, and the DB needs an indexable lookup key.
func GenerateRefreshToken() (raw string, hash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	hash = HashRefreshToken(raw)
	return raw, hash, nil
}

func HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
