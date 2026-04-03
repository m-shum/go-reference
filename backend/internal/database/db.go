package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func Connect() (*sql.DB, error) {
	dbSource := os.Getenv("DB_SOURCE")

	log.Println("Connecting to PostgreSQL...")

	db, err := sql.Open("postgres", dbSource)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	log.Println("Database connection successful")
	return db, nil
}
