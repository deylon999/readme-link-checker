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

const createLinksTableSQL = `
	CREATE TABLE IF NOT EXISTS links (
	id INTEGER PRIMARY KEY,
	scan_id INTEGER NOT NULL REFERENCES scans(id),
	url TEXT NOT NULL,
	result TEXT
)`

type Link struct {
	ID     int64
	ScanID int64
	URL    string
	Result sql.NullString
}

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

	if _, err := db.Exec(createLinksTableSQL); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func CreateScan(db *sql.DB, filename string, urls []string) (int64, error) {
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	result, err := tx.Exec("INSERT INTO scans (filename) VALUES (?)", filename)
	if err != nil {
		return 0, err
	}

	scanID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	for _, address := range urls {
		_, err = tx.Exec("INSERT INTO links (scan_id, url) VALUES (?, ?)", scanID, address)
		if err != nil {
			return 0, err
		}
	}

	err = tx.Commit()
	if err != nil {
		return 0, err
	}

	return scanID, nil
}

func GetLink(db *sql.DB, id int64) (Link, error) {
	var link Link

	row := db.QueryRow("SELECT id, scan_id, url, result FROM links WHERE id = (?)", id)
	err := row.Scan(&link.ID, &link.ScanID, &link.URL, &link.Result)
	if err != nil {
		return link, err
	}

	return link, nil
}
