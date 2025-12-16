package main

import (
    "flag"
    "fmt"
    "os"

    "baloo/internal/queryloader"
)

var version = "v1.0.8"
var cachePath = "state/queries_cache.json.enc"

var loadedEntries = map[string]queryloader.QueryEntry{}

func main() {
    fmt.Printf("🐾 Baloo CLI (version %s)\n\n", version)

    // core CLI flags
    reload := flag.Bool("reload", false, "Reload encrypted queries")
    exportCSV := flag.Bool("export-csv", false, "Export results as CSV")
    list := flag.Bool("list", false, "List all queries")
    severityList := flag.Bool("severity", false, "List queries ordered by severity")
    severityMulti := flag.Bool("severity-multiline", false, "Show multiline severity grouping")

    categoryFilter := flag.String("category", "", "Filter by category")
    componentFilter := flag.String("component", "", "Filter by component")
    severityFilter := flag.String("severity-filter", "", "Filter by severity")

    flag.Parse()

    if *reload {
        doReload()
        return
    }

    // load cache
    if err := loadCache(); err != nil {
        fmt.Println("[ERR] Cache load failed:", err)
        fmt.Println("Please run:\n  ./baloo -reload")
        return
    }

    // register dynamic flags for each query
    for name, entry := range loadedEntries {
        flag.Bool(name, false, entry.Description)
        _ = entry
    }
    flag.Parse()

    // no args defaults to help
    if len(os.Args) == 1 {
        printHelp()
        return
    }

    if *list {
        printList()
        return
    }
    if *severityList {
        printSeverityList()
        return
    }
    if *severityMulti {
        printSeverityMultiline()
        return
    }

    // filter-based execution
    if *categoryFilter != "" || *componentFilter != "" || *severityFilter != "" {
        runFiltered(*categoryFilter, *componentFilter, *severityFilter, *exportCSV)
        return
    }

    // look for a specific named query
    for name := range loadedEntries {
        f := flag.Lookup(name)
        if f != nil && f.Value.String() == "true" {
            runQuery(name, *exportCSV)
            return
        }
    }

    printHelp()
}