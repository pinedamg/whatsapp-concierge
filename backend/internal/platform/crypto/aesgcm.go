package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"

	"whatsapp-concierge/backend/internal/core/domain"
)

var (
	ErrInvalidKey        = errors.New("encryption key must be 64 hex characters (32 bytes)")
	ErrInvalidCiphertext = errors.New("invalid ciphertext")
)

// Box provides AES-256-GCM authenticated encryption for secrets at rest.
type Box struct {
	aead cipher.AEAD
}

// NewBox initializes a Box from a 64-character hex-encoded 32-byte key.
func NewBox(hexKey string) (*Box, error) {
	hexKey = strings.TrimSpace(hexKey)
	if len(hexKey) != domain.EncryptionKeyHexLen {
		return nil, ErrInvalidKey
	}
	key, err := hex.DecodeString(hexKey)
	if err != nil || len(key) != domain.EncryptionKeyBytes {
		return nil, ErrInvalidKey
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("aes cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("gcm: %w", err)
	}
	return &Box{aead: aead}, nil
}

// Encrypt encrypts plaintext and returns a base64-encoded nonce||ciphertext string.
func (b *Box) Encrypt(plaintext string) (string, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("nonce: %w", err)
	}
	ct := b.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ct), nil
}

// Decrypt decodes a base64-encoded nonce||ciphertext string and authenticates it.
func (b *Box) Decrypt(encoded string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", ErrInvalidCiphertext
	}
	ns := b.aead.NonceSize()
	if len(raw) < ns {
		return "", ErrInvalidCiphertext
	}
	nonce, ct := raw[:ns], raw[ns:]
	pt, err := b.aead.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", ErrInvalidCiphertext
	}
	return string(pt), nil
}

// MaskSecret returns a masked representation showing only the last 4 characters ("••••1234").
func MaskSecret(secret string) string {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return ""
	}
	if len(secret) <= domain.SecretMaskVisible {
		return "••••"
	}
	return "••••" + secret[len(secret)-domain.SecretMaskVisible:]
}
