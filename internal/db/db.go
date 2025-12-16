package db

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	_ "github.com/lib/pq"
)

type DBConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"dbname"`
	SSLMode  string `json:"sslmode"`
}

func Connect(config DBConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.User, config.Password, config.DBName, config.SSLMode)

	return sql.Open("postgres", dsn)
}

func LoadConfigFromJSON(data []byte) (DBConfig, error) {
	var config DBConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return DBConfig{}, err
	}
	return config, nil
}

func LoadConfigFromFile(filePath string) (DBConfig, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return DBConfig{}, err
	}
	return LoadConfigFromJSON(data)
}

func ValidateConfig(config DBConfig) error {
	if config.Host == "" || config.User == "" || config.Password == "" || config.DBName == "" {
		return errors.New("missing required database config fields")
	}
	return nil
}