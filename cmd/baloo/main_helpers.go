package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"baloo/internal/queryloader"
)

func doReload() {
	fmt.Println("🔄 Reloading encrypted queries and config...")
	for attempt := 1; attempt <= 3; attempt++ {
		fmt.Printf("Enter passphrase (attempt %d/3): ", attempt)
		reader := bufio.NewReader(os.Stdin)
		passphrase, _ := reader.ReadString('\n')
		passphrase = strings.TrimSpace(passphrase)

		start := time.Now()
		ok := queryloader.LoadEncryptedQueries(passphrase)
		if ok {
			elapsed := time.Since(start)
			fmt.Printf("\n[OK] Queries decrypted and loaded in %s\n", elapsed)
			saveCache()
			return
		}
		fmt.Println("\n[ERR] Decryption failed.")
	}
	fmt.Println("❌ Max attempts reached. Aborting.")
	os.Exit(1)
}

func loadCache() {
	loadedEntries = queryloader.GetLoadedEntries()
}

func saveCache() {
	// Optionally save state or refresh timestamp
}