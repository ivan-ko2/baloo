package queryloader

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const cacheFile = "output/flags_cache.json"

func saveCache(data map[string]QueryEntry) error {
	if err := os.MkdirAll("output", os.ModePerm); err != nil {
		return err
	}
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(cacheFile, jsonData, 0644)
}

func loadCache() (map[string]QueryEntry, error) {
	data, err := os.ReadFile(filepath.Clean(cacheFile))
	if err != nil {
		return nil, err
	}
	var cached map[string]QueryEntry
	if err := json.Unmarshal(data, &cached); err != nil {
		return nil, err
	}
	return cached, nil
}