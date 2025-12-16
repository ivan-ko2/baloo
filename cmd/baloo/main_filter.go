package main

import (
	"fmt"

	"baloo/internal/db"
	"baloo/internal/output"
)

func runQuery(name string, exportCSV bool) {
	entry := loadedEntries[name]

	cfg, err := db.LoadConfig("config/db_config.json.enc")
	if err != nil {
		fmt.Println("[ERR] DB config:", err)
		return
	}

	conn, err := db.Connect(cfg)
	if err != nil {
		fmt.Println("[ERR] DB connect:", err)
		return
	}
	defer conn.Close()

	for _, q := range entry.Queries {
		rows, err := db.RunQuery(conn, q)
		if err != nil {
			fmt.Println("[ERR] Query failed:", err)
			continue
		}

		table, _ := db.RowsToTable(rows)
		if exportCSV {
			output.ToCSV(table, name+".csv")
		} else {
			output.ToTerminal(table)
		}
	}
}