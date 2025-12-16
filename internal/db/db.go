package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"

	"baloo/internal/decrypt"

	_ "github.com/lib/pq"
)

type Config struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"dbname"`
	SSLMode  string `json:"sslmode"`
}

func LoadEncryptedConfig(path, key string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	plain, err := decrypt.DecryptAES(data, key)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(plain, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func Connect(cfg *Config) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)
	dbConn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	return dbConn, dbConn.Ping()
}

func RunQuery(conn *sql.DB, sqlText string) (*sql.Rows, error) {
	return conn.Query(sqlText)
}

func RowsToTable(rows *sql.Rows) ([]map[string]any, error) {
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	table := []map[string]any{}
	for rows.Next() {
		values := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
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