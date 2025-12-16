package queryloader

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"

    "github.com/your/module/internal/decrypt"
)

type QueryEntry struct {
    Name        string   `json:"name"`
    Category    string   `json:"category"`
    Component   string   `json:"component"`
    Severity    string   `json:"severity"`
    Tags        string   `json:"tags"`
    Query       string   `json:"query"`
    Description string   `json:"description"`
}

func LoadEncryptedQueries(dir string) ([]QueryEntry, error) {
    files, err := filepath.Glob(filepath.Join(dir, "*.json.enc"))
    if err != nil {
        return nil, err
    }

    var entries []QueryEntry
    for _, file := range files {
        raw, err := decrypt.FromFile(file)
        if err != nil {
            fmt.Printf("[WARN] Skipped %s: %v\n", file, err)
            continue
        }

        var group []QueryEntry
        if err := json.Unmarshal(raw, &group); err != nil {
            fmt.Printf("[WARN] Failed to unmarshal %s: %v\n", file, err)
            continue
        }

        entries = append(entries, group...)
    }

    return entries, nil
}