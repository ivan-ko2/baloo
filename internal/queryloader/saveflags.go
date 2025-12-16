package queryloader

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func SaveFlagDescriptions(path string, entries map[string]QueryEntry) error {
	flags := make(map[string]string)
	for name, entry := range entries {
		flags[name] = entry.Description
	}

	dir := filepath.Dir(path)
	if dir != "." {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}

	data, err := json.MarshalIndent(flags, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}