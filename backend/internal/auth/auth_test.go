package auth

import (
	"strings"
	"testing"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("strong-passphrase-123")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if hash == "strong-passphrase-123" {
		t.Fatalf("password hash must not equal plaintext")
	}
	if !IsBcryptHash(hash) {
		t.Fatalf("expected bcrypt hash prefix, got %q", hash)
	}
	if !VerifyPassword(hash, "strong-passphrase-123") {
		t.Fatalf("expected correct password to verify")
	}
	if VerifyPassword(hash, "wrong-password") {
		t.Fatalf("expected wrong password to fail verification")
	}
	if VerifyPassword("plaintext", "plaintext") {
		t.Fatalf("expected non-bcrypt stored value to fail verification")
	}
}

func TestHashPassword_TooShort(t *testing.T) {
	if _, err := HashPassword("short"); err != ErrPasswordTooShort {
		t.Fatalf("expected ErrPasswordTooShort, got %v", err)
	}
}

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail("  Demo@EcoLedger.Local ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "demo@ecoledger.local" {
		t.Fatalf("expected normalized email, got %q", got)
	}
	for _, bad := range []string{"", "notanemail", "@example.com", "a@b", "a@.com", "a@b."} {
		if _, err := NormalizeEmail(bad); err != ErrInvalidEmail {
			t.Errorf("expected ErrInvalidEmail for %q, got %v", bad, err)
		}
	}
}

func TestGenerateSessionToken(t *testing.T) {
	raw1, hash1, err := GenerateSessionToken()
	if err != nil {
		t.Fatalf("GenerateSessionToken failed: %v", err)
	}
	raw2, hash2, err := GenerateSessionToken()
	if err != nil {
		t.Fatalf("GenerateSessionToken failed: %v", err)
	}
	if raw1 == raw2 || hash1 == hash2 {
		t.Fatalf("session tokens must be unique")
	}
	if strings.Contains(hash1, raw1) || hash1 == raw1 {
		t.Fatalf("stored token hash must not expose raw token")
	}
	if HashToken(raw1) != hash1 {
		t.Fatalf("HashToken(raw1) must match returned hash1")
	}
	if len(raw1) < 40 {
		t.Fatalf("raw token too short: %d", len(raw1))
	}
	if len(hash1) != 64 {
		t.Fatalf("expected 64-char SHA-256 hex digest, got %d", len(hash1))
	}
}
