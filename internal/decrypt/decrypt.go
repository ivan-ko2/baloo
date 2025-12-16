package decrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
	"os"
)

// ==============================
// Key handling
// ==============================

// normalizeKey converts a passphrase into a 32‑byte AES key
func normalizeKey(passphrase []byte) []byte {
	key := make([]byte, 32)
	copy(key, passphrase)
	return key
}

// ==============================
// Encryption
// ==============================

// EncryptAES encrypts plaintext using AES‑256‑GCM
func EncryptAES(plaintext []byte, passphrase []byte) ([]byte, error) {
	key := normalizeKey(passphrase)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("new cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("new gcm: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("nonce gen: %w", err)
	}

	// nonce || ciphertext
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// ==============================
// Decryption
// ==============================

// DecryptAES decrypts AES‑256‑GCM encrypted data
func DecryptAES(ciphertext []byte, passphrase []byte) ([]byte, error) {
	key := normalizeKey(passphrase)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("new cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("new gcm: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce := ciphertext[:nonceSize]
	data := ciphertext[nonceSize:]

	plain, err := gcm.Open(nil, nonce, data, nil)
	if err != nil {
		return nil, fmt.Errorf("gcm open: %w", err)
	}

	return plain, nil
}

// ==============================
// File helpers (USED BY queryloader)
// ==============================

// FromFile reads raw bytes from file (NO decryption here)
func FromFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return data, nil
}