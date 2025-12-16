package queryloader

import (
    "encoding/json"
    "errors"
    "fmt"
    "baloo/internal/decrypt"
)

type QueryEntry struct {
    Name     string `json:"name"`
    Query    string `json:"query"`
    Category string `json:"category"`
    Component string `json:"component"`
    Severity string `json:"severity"`
    Tags     string `json:"tags"`
}

var LoadedEntries []QueryEntry

func LoadEncryptedQueries(encPath string) error {
    decrypted, err := decrypt.FromFile(encPath)
    if err != nil {
        return fmt.Errorf("decrypt %s: %w", encPath, err)
    }

    if err := json.Unmarshal(decrypted, &LoadedEntries); err != nil {
        return fmt.Errorf("unmarshal %s: %w", encPath, err)
    }

    if len(LoadedEntries) == 0 {
        return errors.New("no queries loaded")
    }

    return nil
}