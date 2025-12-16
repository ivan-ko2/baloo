package queryloader

import (
    "encoding/json"
    "errors"
    "fmt"
    "path/filepath"

    "baloo/internal/decrypt"
)

type QueryEntry struct {
    Name        string            `json:"name"`
    Description string            `json:"description"`
    Tags        map[string]any    `json:"tags"` 
    Queries     []string          `json:"queries"`
}

type RawQueryFile map[string]map[string][]QueryEntry

// LoadEncryptedQueries decrypts all .json.enc query files in the "queries" folder
// using the provided passphrase, and returns a flattened map of query name → QueryEntry.
func LoadEncryptedQueries(passphrase string) (map[string]QueryEntry, error) {
    dir := "queries"
    all := make(map[string]QueryEntry)

    files, err := filepath.Glob(filepath.Join(dir, "*.json.enc"))
    if err != nil {
        return nil, fmt.Errorf("glob queries: %w", err)
    }
    if len(files) == 0 {
        return nil, errors.New("no encrypted query files found")
    }

    for _, file := range files {
        plain, err := decrypt.FromFile(file, passphrase)
        if err != nil {
            return nil, fmt.Errorf("decrypt %s: %w", file, err)
        }

        var raw RawQueryFile
        if err := json.Unmarshal(plain, &raw); err != nil {
            return nil, fmt.Errorf("unmarshal %s: %w", file, err)
        }

        for _, category := range raw {
            for _, group := range category {
                for _, entry := range group {
                    if entry.Name == "" {
                        continue
                    }
                    all[entry.Name] = entry
                }
            }
        }
    }

    if len(all) == 0 {
        return nil, errors.New("no query entries loaded")
    }
    return all, nil
}