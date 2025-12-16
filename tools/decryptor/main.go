package main

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run main.go <source_file.enc> <output_file>")
		os.Exit(1)
	}

	keyInput := os.Getenv("BALOO_KEY")
	if keyInput == "" {
		fmt.Println("❌ BALOO_KEY not set")
		os.Exit(1)
	}

	key := make([]byte, 32)
	copy(key, []byte(keyInput))

	encData, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Printf("❌ Cannot read encrypted file: %v\n", err)
		os.Exit(1)
	}

	plaintext, err := decryptAES(encData, key)
	if err != nil {
		fmt.Printf("❌ Decryption failed: %v\n", err)
		os.Exit(1)
	}

	var tmp interface{}
	if err := json.Unmarshal(plaintext, &tmp); err != nil {
		fmt.Printf("❌ Decrypted file is not valid JSON: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(os.Args[2], plaintext, 0644); err != nil {
		fmt.Printf("❌ Failed to write output file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Decrypted: %s\n", os.Args[2])
}

func decryptAES(ciphertext []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := aesgcm.NonceSize()
	nonce, ct := ciphertext[:nonceSize], ciphertext[nonceSize:]

	return aesgcm.Open(nil, nonce, ct, nil)
}