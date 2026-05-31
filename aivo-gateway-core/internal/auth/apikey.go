package auth

import (
	"crypto/sha256"
	"encoding/hex"
)

// HashAPIKey returns SHA-256 hex digest for developer_api_keys.key_hash lookup.
func HashAPIKey(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
