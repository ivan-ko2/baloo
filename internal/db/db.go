package db

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"strings"
)

// Config holds the database connection parameters
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// Connect opens a connection to the database using the provided config
func Connect(cfg Config) (*sql.DB, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)
	return sql.Open("postgres", connStr)
}

// RunQuery executes a SQL query and returns the resulting rows
func RunQuery(db *sql.DB, query string) (*sql.Rows, error) {
	return db.Query(query)
}

// RowsToTable converts sql.Rows to a slice of maps for output formatting
func RowsToTable(rows *sql.Rows) ([]map[string]any, error) {
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var table []map[string]any
	for rows.Next() {
		values := make([]any, len(cols))
		pointers := make([]any, len(cols))
		for i := range values {
			pointers[i] = &values[i]
		}

		if err := rows.Scan(pointers...); err != nil {
			return nil, err
		}

		row := make(map[string]any)
		for i, col := range cols {
			row[col] = values[i]
		}
		table = append(table, row)
	}
	return table, nil
}