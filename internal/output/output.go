package output

import (
	"encoding/csv"
	"fmt"
	"os"
)

func ExportCSV(filename string, headers []string, rows [][]string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write(headers); err != nil {
		return err
	}

	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	fmt.Printf("✅ Exported to %s\n", filename)
	return nil
}