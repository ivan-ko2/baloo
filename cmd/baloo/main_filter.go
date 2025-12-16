package main

import (
	"baloo/internal/queryloader"
	"fmt"
)

func runFiltered(category, component, severity string, exportCSV bool) {
	fmt.Println("🔎 Running filtered query set:")
	for name, entry := range loadedEntries {
		if (category == "" || entry.Category == category) &&
			(component == "" || entry.Component == component) &&
			(severity == "" || entry.Severity == severity) {
			runQuery(name, entry)
		}
	}
}