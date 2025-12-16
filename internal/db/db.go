package db

import (
	"database/sql"

	_ "github.com/lib/pq"
)

type Config struct {
	DSN string
}

func LoadConfig(path string) (*Config, error) {
	return &Config{DSN: ""}, nil
}

func Connect(cfg *Config) (*sql.DB, error) {
	return sql.Open("postgres", cfg.DSN)
}

func RunQuery(db *sql.DB, q string) (*sql.Rows, error) {
	return db.Query(q)
}

func RowsToTable(rows *sql.Rows) ([]map[string]any, error) {
	defer rows.Close()
	cols, _ := rows.Columns()
	res := []map[string]any{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		rows.Scan(ptrs...)
		row := map[string]any{}
		for i, c := range cols {
			row[c] = vals[i]
		}
		res = append(res, row)
	}
	return res, nil
}