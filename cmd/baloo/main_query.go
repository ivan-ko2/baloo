package main

import (
	"baloo/internal/queryloader"
	"fmt"
)

func runQuery(name string, entry queryloader.QueryEntry) {
	fmt.Printf("▶️  Running query: %s\n", name)
	fmt.Printf("Category: %s\nComponent: %s\nSeverity: %s\n", entry.Category, entry.Component, entry.Severity)
	fmt.Println("Query:")
	fmt.Println(entry.Query)
}