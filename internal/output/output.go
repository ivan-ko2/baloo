package output

import (
	"encoding/csv"
	"fmt"
	"os"
)

func ToCSV(table []map[string]any, file string) {
	f, _ := os.Create(file)
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()

	if len(table) == 0 {
		return
	}
	headers := []string{}
	for h := range table[0] {
		headers = append(headers, h)
	}
	w.Write(headers)

	for _, r := range table {
		row := []string{}
		for _, h := range headers {
			row = append(row, fmt.Sprint(r[h]))
		}
		w.Write(row)
	}
}

func ToTerminal(table []map[string]any) {
	for _, r := range table {
		fmt.Println(r)
	}
}