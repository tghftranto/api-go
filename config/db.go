package config

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func DbPorto() (*sql.DB, error) {
	if err := LoadEnv(); err != nil {
		return nil, err
	}

	host := os.Getenv("DB_PORTO_HOST")
	port := os.Getenv("DB_PORTO_PORT")
	user := os.Getenv("DB_PORTO_USER")
	password := os.Getenv("DB_PORTO_PASSWORD")
	dbName := os.Getenv("DB_PORTO_NAME")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local", user, password, host, port, dbName)

	database, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("Gagal konek ke database: %w", err)
	}

	database.SetMaxOpenConns(25)
	database.SetMaxIdleConns(10)

	if err := database.Ping(); err != nil {
		database.Close()
		return nil, fmt.Errorf("Gagal konek ke database: %w", err)
	}

	DB = database

	return DB, nil
}
