package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run main.go <source_file> <output_file>")
		os.Exit(1)
	}

	keyInput := os.Getenv("BALOO_KEY")
	if keyInput == "" {
		fmt.Println("❌ BALOO_KEY not set")
		os.Exit(1)
	}

	key := make([]byte, 32)
	copy(key, []byte(keyInput))

	sourcePath := os.Args[1]
	outputPath := os.Args[2]

	plainData, err := os.ReadFile(sourcePath)
	if err != nil {
		fmt.Printf("❌ Error reading source file: %v\n", err)
		os.Exit(1)
	}

	var tmp interface{}
	if err := json.Unmarshal(plainData, &tmp); err != nil {
		fmt.Printf("❌ Invalid JSON in source file: %v\n", err)
		os.Exit(1)
	}

	ciphertext, err := encryptAES(plainData, key)
	if err != nil {
		fmt.Printf("❌ Encryption failed: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(outputPath, ciphertext, 0644); err != nil {
		fmt.Printf("❌ Failed to write output file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Encrypted: %s\n", outputPath)
	fmt.Printf("✅ Plaintext kept: %s\n", sourcePath)
}

func encryptAES(plaintext []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, aesgcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	return aesgcm.Seal(nonce, nonce, plaintext, nil), nil
}