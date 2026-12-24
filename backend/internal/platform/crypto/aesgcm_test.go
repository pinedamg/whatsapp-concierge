package crypto_test

import (
	"strings"
	"testing"

	"whatsapp-concierge/backend/internal/platform/crypto"
)

const testKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
const wrongKey = "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"

func TestBoxRoundTrip(t *testing.T) {
	box, err := crypto.NewBox(testKey)
	if err != nil {
		t.Fatalf("NewBox: %v", err)
	}
	ct, err := box.Encrypt("super-secret-api-key")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if ct == "super-secret-api-key" {
		t.Fatal("ciphertext must not match plaintext")
	}
	pt, err := box.Decrypt(ct)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if pt != "super-secret-api-key" {
		t.Fatalf("got %q, want %q", pt, "super-secret-api-key")
	}
}

func TestBoxWrongKey(t *testing.T) {
	b1, _ := crypto.NewBox(testKey)
	b2, _ := crypto.NewBox(wrongKey)
	ct, err := b1.Encrypt("secret")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if _, err := b2.Decrypt(ct); err == nil {
		t.Fatal("expected error decrypting with wrong key")
	}
}

func TestNewBoxInvalidKey(t *testing.T) {
	if _, err := crypto.NewBox("short"); err == nil {
		t.Fatal("expected error for short key")
	}
	if _, err := crypto.NewBox(strings.Repeat("z", 64)); err == nil {
		t.Fatal("expected error for non-hex key")
	}
}

func TestMaskSecret(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"abc", "••••"},
		{"1234", "••••"},
		{"sk-ant-1234", "••••1234"},
	}
	for _, tc := range tests {
		if got := crypto.MaskSecret(tc.in); got != tc.want {
			t.Errorf("MaskSecret(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
