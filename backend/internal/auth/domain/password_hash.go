package domain

import (
	"crypto/rand"
	"encoding/base64"
	"strings"

	"golang.org/x/crypto/argon2"
)

// VerifyPassword membandingkan password dengan argon2id hash.
// Format hash: $argon2id$v=19$m=65536,t=1,p=2$salt$hash
func VerifyPassword(password, encoded string) bool {
	salt, hash, ok := decodeHash(encoded)
	if !ok {
		return false
	}
	computed := argon2.IDKey([]byte(password), salt, 1, 64*1024, 2, 32)
	return string(computed) == string(hash)
}

// HashPassword membuat argon2id hash untuk password.
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, 1, 64*1024, 2, 32)
	encoded := base64.RawStdEncoding.EncodeToString(hash)
	saltStr := base64.RawStdEncoding.EncodeToString(salt)
	return "$argon2id$v=19$m=65536,t=1,p=2$" + saltStr + "$" + encoded, nil
}

// decodeHash memecah hash argon2id menjadi salt + hash.
func decodeHash(encoded string) ([]byte, []byte, bool) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return nil, nil, false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return nil, nil, false
	}
	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return nil, nil, false
	}
	return salt, hash, true
}
