package output

import (
	"encoding/json"
	"io"
)

// writeJSON is an internal helper used by output.go
func writeJSON(w io.Writer, data any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}
