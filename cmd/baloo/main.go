package main

import (
    "flag"
    "fmt"
    "os"

    "baloo/internal/queryloader"
)

var version = "v1.0.8"

var (
    loadedEntries = map[string]queryloader.QueryEntry{}
    cacheLoaded   = false
)

func main() {
    fmt.Printf("🐾 Baloo CLI (version %s)\n\n", version)

    reload := flag.Bool("reload", false, "Reload encrypted queries")
    list := flag.Bool("list", false, "List queries")
    severity := flag.Bool("severity", false, "List by severity")
    severityMulti := flag.Bool("severity-multiline", false, "Grouped severity view")
    exportCSV := flag.Bool("export-csv", false, "Export CSV")

    category := flag.String("category", "", "")
    component := flag.String("component", "", "")
    severityFilter := flag.String("severity-filter", "", "")

    flag.Parse()

    if *reload {
        doReload()
        return
    }

    if !cacheLoaded {
        if err := loadCache(); err != nil {
            fmt.Println("[ERR] Queries not loaded — please run:")
            fmt.Println("  ./baloo -reload")
            return
        }
    }

    if *list {
        printList()
        return
    }
    if *severity {
        printSeverityList()
        return
    }
    if *severityMulti {
        printSeverityMultiline()
        return
    }

    if *category != "" || *component != "" || *severityFilter != "" {
        runFiltered(*category, *component, *severityFilter, *exportCSV)
        return
    }

    for name := range loadedEntries {
        flag.Bool(name, false, loadedEntries[name].Description)
    }
    flag.Parse()

    for name := range loadedEntries {
        if f := flag.Lookup(name); f != nil && f.Value.String() == "true" {
            runQuery(name, *exportCSV)
            return
        }
    }

    printHelp()
}