package output

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strings"
)

func ToCSV(table []map[string]any, filename string) error {
	if len(table) == 0 {
		return fmt.Errorf("no rows")
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	keys := []string{}
	for k := range table[0] {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	writer.Write(keys)

	for _, row := range table {
		rec := []string{}
		for _, k := range keys {
			rec = append(rec, fmt.Sprint(row[k]))
		}
		writer.Write(rec)
	}

	return nil
}

func ToTerminal(table []map[string]any) {
	if len(table) == 0 {
		fmt.Println("(no rows)")
		return
	}

	keys := []string{}
	for k := range table[0] {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	fmt.Println(strings.Join(keys, "\t"))
	for _, row := range table {
		line := []string{}
		for _, k := range keys {
			line = append(line, fmt.Sprint(row[k]))
		}
		fmt.Println(strings.Join(line, "\t"))
	}
}