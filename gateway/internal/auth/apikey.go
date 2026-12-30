package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidAPIKey = errors.New("invalid API key")

// GenerateAPIKey returns a plaintext key for one-time display, its public lookup
// prefix, and a peppered HMAC digest suitable for database storage.
func GenerateAPIKey(pepper string) (plain, prefix string, digest []byte, err error) {
	if len(pepper) < 32 {
		return "", "", nil, fmt.Errorf("API key pepper must contain at least 32 characters")
	}
	var prefixBytes [4]byte
	var secretBytes [32]byte
	if _, err = rand.Read(prefixBytes[:]); err != nil {
		return "", "", nil, fmt.Errorf("generate key prefix: %w", err)
	}
	if _, err = rand.Read(secretBytes[:]); err != nil {
		return "", "", nil, fmt.Errorf("generate key secret: %w", err)
	}
	prefix = "cc_test_" + hex.EncodeToString(prefixBytes[:])
	secret := base64.RawURLEncoding.EncodeToString(secretBytes[:])
	plain = prefix + "_" + secret
	digest = HashSecret(pepper, secret)
	return plain, prefix, digest, nil
}

func ParseAPIKey(plain string) (prefix, secret string, err error) {
	parts := strings.Split(plain, "_")
	if len(parts) != 4 || parts[0] != "cc" || parts[1] != "test" || len(parts[2]) != 8 || parts[3] == "" {
		return "", "", ErrInvalidAPIKey
	}
	if _, decodeErr := hex.DecodeString(parts[2]); decodeErr != nil {
		return "", "", ErrInvalidAPIKey
	}
	if decoded, decodeErr := base64.RawURLEncoding.DecodeString(parts[3]); decodeErr != nil || len(decoded) != 32 {
		return "", "", ErrInvalidAPIKey
	}
	return strings.Join(parts[:3], "_"), parts[3], nil
}

func HashSecret(pepper, secret string) []byte {
	mac := hmac.New(sha256.New, []byte(pepper))
	_, _ = mac.Write([]byte(secret))
	return mac.Sum(nil)
}

func EqualDigest(a, b []byte) bool {
	return hmac.Equal(a, b)
}
