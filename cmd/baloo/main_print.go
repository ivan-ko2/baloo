package main

import (
	"fmt"
	"sort"
)

func printHelp() {
	fmt.Println("Usage:")
	fmt.Println("  -reload              Reload CLI flags from encrypted queries")
	fmt.Println("  -export-csv          Export results as CSV")
	fmt.Println("  -list                List all queries (one line per entry)")
	fmt.Println("  -severity            List all queries ordered by severity (one line)")
	fmt.Println("  -severity-multiline  Show multiline group view by severity -> cat -> comp")
	fmt.Println()
}

func printList() {
	fmt.Println("📜 Available Queries:")
	for name := range loadedEntries {
		fmt.Printf("• %s\n", name)
	}
}

func printSeverityList() {
	fmt.Println("📊 Queries by Severity:")
	var keys []string
	for k := range loadedEntries {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		q := loadedEntries[k]
		fmt.Printf("[%s] %s → %s → %s\n", q.Severity, q.Category, q.Component, k)
	}
}

func printSeverityMultiline() {
	fmt.Println("📊 Grouped View: Severity → Category → Component")
	// Implement grouping logic if needed
}