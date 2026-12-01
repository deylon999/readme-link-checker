package store

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

const createScansTableSQL = `
	CREATE TABLE IF NOT EXISTS scans (
    id INTEGER PRIMARY KEY,
    filename TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
)`

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	if _, err := db.Exec(createScansTableSQL); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
