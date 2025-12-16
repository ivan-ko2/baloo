package decrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"fmt"
	"os"
)

func FromFile(path, passphrase string) ([]byte, error) {
	ciphertext, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file failed: %w", err)
	}
	return DecryptAES(ciphertext, passphrase)
}

func DecryptAES(cipherData []byte, passphrase string) ([]byte, error) {
	key := make([]byte, 32)
	copy(key, []byte(passphrase))

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("new cipher failed: %w", err)
	}
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("new GCM failed: %w", err)
	}

	nonceSize := aesgcm.NonceSize()
	if len(cipherData) < nonceSize {
		return nil, fmt.Errorf("cipher data too short")
	}
	nonce, ciphertext := cipherData[:nonceSize], cipherData[nonceSize:]
	plain, err := aesgcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("gcm open failed: %w", err)
	}
	return plain, nil
}