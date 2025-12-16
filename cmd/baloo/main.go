package main

import (
    "bufio"
    "flag"
    "fmt"
    "os"
    "sort"
    "strings"
    "time"

    "baloo/internal/db"
    "baloo/internal/output"
    "baloo/internal/queryloader"
)

var version = "v1.0.7"
var decryptedQueries = map[string]queryloader.QueryEntry{}

const keyRetryLimit = 3

func main() {
    fmt.Printf("🐾 Baloo CLI (version %s)\n\n", version)

    // core flags
    reload := flag.Bool("reload", false, "Reload encrypted queries into memory")
    exportCSV := flag.Bool("export-csv", false, "Export query results as CSV")
    list := flag.Bool("list", false, "List all queries (one line per entry)")
    severityList := flag.Bool("severity", false, "List all queries ordered by severity")
    severityMulti := flag.Bool("severity-multiline", false, "Show multiline group view by severity → category → component")

    // filters
    categoryFilter := flag.String("category", "", "Filter queries by category")
    componentFilter := flag.String("component", "", "Filter queries by component")
    severityFilter := flag.String("severity-filter", "", "Filter queries by severity")

    flag.Parse()

    if *reload {
        doReload()
        return
    }

    if len(decryptedQueries) == 0 {
        fmt.Println("[ERR] Queries not loaded — please run:\n  ./baloo -reload")
        return
    }

    // Register dynamic flags
    for name, entry := range decryptedQueries {
        flag.Bool(name, false, entry.Description)
        _ = entry
    }
    flag.Parse()

    // no args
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

    // filters
    if *categoryFilter != "" || *componentFilter != "" || *severityFilter != "" {
        runFiltered(*categoryFilter, *componentFilter, *severityFilter, *exportCSV)
        return
    }

    for name := range decryptedQueries {
        f := flag.Lookup(name)
        if f != nil && f.Value.String() == "true" {
            runQuery(name, *exportCSV)
            return
        }
    }

    printHelp()
}

func doReload() {
    var entries map[string]queryloader.QueryEntry
    var err error

    for attempt := 1; attempt <= keyRetryLimit; attempt++ {
        pass := promptPass(fmt.Sprintf("Enter passphrase (attempt %d/%d): ", attempt, keyRetryLimit))
        entries, err = queryloader.LoadEncryptedQueries(pass)
        if err == nil {
            fmt.Printf("\n[OK] Queries decrypted and loaded: %d\n\n", len(entries))
            decryptedQueries = entries
            return
        }
        fmt.Println("[ERR] Decryption failed:", err)
        time.Sleep(300 * time.Millisecond)
    }
    fmt.Println("\n[ERR] Reload failed after maximum attempts")
}

func promptPass(prompt string) string {
    fmt.Print(prompt)
    reader := bufio.NewReader(os.Stdin)
    text, _ := reader.ReadString('\n')
    return strings.TrimSpace(text)
}

func runQuery(name string, exportCSV bool) {
    entry := decryptedQueries[name]

    cfg, err := db.LoadEncryptedConfig("config/db_config.json.enc", "")
    if err != nil {
        fmt.Println("[ERR] Load DB config failed:", err)
        return
    }

    conn, err := db.Connect(cfg)
    if err != nil {
        fmt.Println("[ERR] DB connect failed:", err)
        return
    }
    defer conn.Close()

    fmt.Printf("▶️  Running: %s — %s\n\n", name, entry.Description)

    for _, q := range entry.Queries {
        rows, err := db.RunQuery(conn, q)
        if err != nil {
            fmt.Printf("[ERR] Query failed: %v\n", err)
            continue
        }
        table, err := db.RowsToTable(rows)
        if err != nil {
            fmt.Println("[ERR] Parse rows failed:", err)
            continue
        }
        if exportCSV {
            outFile := fmt.Sprintf("output/%s.csv", name)
            output.ToCSV(table, outFile)
            fmt.Println("[OK] CSV exported to:", outFile)
        } else {
            output.ToTerminal(table)
        }
    }
}

func printHelp() {
    fmt.Println("Usage:")
    fmt.Println("  -reload               Reload encrypted queries into memory")
    fmt.Println("  -export-csv           Export results as CSV")
    fmt.Println("  -list                 List all queries (one line)")
    fmt.Println("  -severity             List all queries ordered by severity")
    fmt.Println("  -severity-multiline   Show multiline grouped view by severity → category → component")
    fmt.Println("  -category <name>      Filter queries by category")
    fmt.Println("  -component <name>     Filter queries by component")
    fmt.Println("  -severity-filter <s>  Filter queries by severity\n")

    fmt.Println("Available named query flags:")
    names := []string{}
    for name := range decryptedQueries {
        names = append(names, name)
    }
    sort.Strings(names)
    for _, name := range names {
        fmt.Printf("  -%-30s %s\n", name, decryptedQueries[name].Description)
    }
    fmt.Println()
}

func printList() {
    names := []string{}
    for name := range decryptedQueries {
        names = append(names, name)
    }
    sort.Strings(names)
    for _, name := range names {
        fmt.Printf("%-30s — %s\n", name, decryptedQueries[name].Description)
    }
}

func printSeverityList() {
    type info struct {
        name, sev, desc string
    }
    list := []info{}
    for name, e := range decryptedQueries {
        list = append(list, info{name, fmt.Sprint(e.Tags["severity"]), e.Description})
    }
    sort.Slice(list, func(i, j int) bool {
        if list[i].sev != list[j].sev {
            return list[i].sev < list[j].sev
        }
        return list[i].name < list[j].name
    })
    for _, e := range list {
        fmt.Printf("%-30s — [%s] %s\n", e.name, e.sev, e.desc)
    }
}

func printSeverityMultiline() {
    type info struct {
        name, cat, comp, sev, desc string
    }
    list := []info{}
    for name, e := range decryptedQueries {
        list = append(list, info{
            name,
            fmt.Sprint(e.Tags["category"]),
            fmt.Sprint(e.Tags["component"]),
            fmt.Sprint(e.Tags["severity"]),
            e.Description,
        })
    }
    sort.Slice(list, func(i, j int) bool {
        if list[i].sev != list[j].sev {
            return list[i].sev < list[j].sev
        }
        if list[i].cat != list[j].cat {
            return list[i].cat < list[j].cat
        }
        if list[i].comp != list[j].comp {
            return list[i].comp < list[j].comp
        }
        return list[i].name < list[j].name
    })

    curSev := ""
    for _, e := range list {
        if e.sev != curSev {
            curSev = e.sev
            fmt.Printf("\n🟥 Severity: %s\n", curSev)
        }
        fmt.Printf("  %-30s %s\n", e.name, e.desc)
    }
    fmt.Println()
}

func runFiltered(cat, comp, sev string, exportCSV bool) {
    for name, entry := range decryptedQueries {
        if cat != "" && entry.Tags["category"] != cat {
            continue
        }
        if comp != "" && entry.Tags["component"] != comp {
            continue
        }
        if sev != "" && entry.Tags["severity"] != sev {
            continue
        }
        runQuery(name, exportCSV)
    }
}