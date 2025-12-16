package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"baloo/internal/queryloader"
)

func doReload() {
	reader := bufio.NewReader(os.Stdin)

	for attempt := 1; attempt <= 3; attempt++ {
		fmt.Printf("Enter passphrase (attempt %d/3): ", attempt)
		pass, _ := reader.ReadString('\n')
		pass = strings.TrimSpace(pass)

		entries, err := queryloader.LoadEncryptedQueries(pass)
		if err == nil {
			loadedEntries = entries
			cacheLoaded = true
			fmt.Printf("\n[OK] Queries decrypted and loaded: %d\n\n", len(entries))
			return
		}
		fmt.Println("\n[ERR] Decryption failed:", err)
	}
}

func loadCache() error {
	entries, err := queryloader.LoadCachedQueries()
	if err != nil {
		return err
	}
	loadedEntries = entries
	cacheLoaded = true
	return nil
}