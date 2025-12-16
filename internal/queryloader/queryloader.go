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

    for _, f := range files {
        decrypted, derr := decrypt.FromFile(f, passphrase)
        if derr != nil {
            return nil, fmt.Errorf("decrypt %s: %w", f, derr)
        }
        var raw RawQueryFile
        if err := json.Unmarshal(decrypted, &raw); err != nil {
            return nil, fmt.Errorf("unmarshal %s: %w", f, err)
        }

        for _, categories := range raw {
            for _, group := range categories {
                for _, e := range group {
                    if e.Name == "" {
                        continue
                    }
                    all[e.Name] = e
                }
            }
        }
    }

    if len(all) == 0 {
        return nil, errors.New("no query definitions loaded")
    }

    return all, nil
}

func MarshalFull(entries map[string]QueryEntry) ([]byte, error) {
    return json.MarshalIndent(entries, "", "  ")
}

func UnmarshalFull(data []byte) (map[string]QueryEntry, error) {
    var m map[string]QueryEntry
    if err := json.Unmarshal(data, &m); err != nil {
        return nil, err
    }
    return m, nil
}