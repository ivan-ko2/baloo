package main

import (
    "flag"
    "fmt"
    "os"

    "baloo/internal/queryloader"
)

var version = "v1.0.8"

var loadedEntries map[string]queryloader.QueryEntry

func main() {
    fmt.Printf("🐾 Baloo CLI (version %s)\n\n", version)

    loadCache()

    reload := flag.Bool("reload", false, "Reload encrypted queries")
    list := flag.Bool("list", false, "List all queries (one line per entry)")
    severity := flag.Bool("severity", false, "List all queries ordered by severity")
    severityMultiline := flag.Bool("severity-multiline", false, "Show multiline group view by severity → category → component")

    category := flag.String("category", "", "Filter queries by category")
    component := flag.String("component", "", "Filter queries by component")
    severityFilter := flag.String("severity-filter", "", "Filter queries by severity")
    exportCSV := flag.Bool("export-csv", false, "Export results as CSV")

    flag.Parse()

    if *reload {
        doReload()
        return
    }

    if *list {
        printList()
        return
    }

    if *severity {
        printSeverityList()
        return
    }

    if *severityMultiline {
        printSeverityMultiline()
        return
    }

    if *category != "" || *component != "" || *severityFilter != "" {
        runFiltered(*category, *component, *severityFilter, *exportCSV)
        return
    }

    if flag.NArg() == 1 {
        name := flag.Arg(0)
        entry, ok := loadedEntries[name]
        if !ok {
            fmt.Fprintf(os.Stderr, "[ERR] Query not found: %s\n", name)
            os.Exit(1)
        }
        runQuery(name, entry)
        return
    }

    printHelp()
}