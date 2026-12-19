package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	SessionCookieName = "ecoledger_session"
	SessionTTL        = 24 * time.Hour
	MinPasswordLength = 8
	tokenByteLen      = 32
)

var (
	ErrPasswordTooShort = errors.New("password must be at least 8 characters")
	ErrInvalidEmail     = errors.New("valid email address is required")
)

// HashPassword hashes a plaintext password with bcrypt using bcrypt.DefaultCost.
func HashPassword(password string) (string, error) {
	if len(password) < MinPasswordLength {
		return "", ErrPasswordTooShort
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPassword compares a bcrypt hash with a plaintext password in constant time.
func VerifyPassword(hash, password string) bool {
	if !IsBcryptHash(hash) || password == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// IsBcryptHash reports whether s looks like a valid bcrypt modular crypt string.
func IsBcryptHash(s string) bool {
	return len(s) >= 59 && (strings.HasPrefix(s, "$2a$") || strings.HasPrefix(s, "$2b$") || strings.HasPrefix(s, "$2y$"))
}

// NormalizeEmail trims whitespace and lowercases an email address.
func NormalizeEmail(email string) (string, error) {
	e := strings.ToLower(strings.TrimSpace(email))
	if e == "" || !strings.Contains(e, "@") || strings.HasPrefix(e, "@") || strings.HasSuffix(e, "@") {
		return "", ErrInvalidEmail
	}
	local, domain, ok := strings.Cut(e, "@")
	if !ok || local == "" || !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "", ErrInvalidEmail
	}
	return e, nil
}

// GenerateSessionToken creates a cryptographically random opaque token and returns
// both the raw base64url token (for the client cookie) and its SHA-256 hex digest (for DB storage).
func GenerateSessionToken() (rawToken string, tokenHash string, err error) {
	buf := make([]byte, tokenByteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	rawToken = base64.RawURLEncoding.EncodeToString(buf)
	tokenHash = HashToken(rawToken)
	return rawToken, tokenHash, nil
}

// HashToken returns the SHA-256 hex digest of a raw session token.
func HashToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

// DummyHash is a valid bcrypt hash used to mitigate user-enumeration timing differences
// when a login attempt targets a non-existent email address.
var dummyHash string

func init() {
	h, err := bcrypt.GenerateFromPassword([]byte("timing-equalizer-placeholder"), bcrypt.DefaultCost)
	if err == nil {
		dummyHash = string(h)
	}
}

// ConsumeDummyCompare performs a bcrypt comparison against a dummy hash.
func ConsumeDummyCompare(password string) {
	if dummyHash != "" {
		_ = bcrypt.CompareHashAndPassword([]byte(dummyHash), []byte(password))
	}
}
