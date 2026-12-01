package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "linkcheck.db")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM scans").Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Errorf("В таблице scans %d строк, ожидали 0", count)
	}
}

func TestLinkStartsWithoutResult(t *testing.T) {
	path := filepath.Join(t.TempDir(), "linkcheck.db")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}

	if _, err = db.Exec("INSERT INTO scans (id, filename) VALUES (12, 'README.MD')"); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec("INSERT INTO links (scan_id, url) VALUES (12, 'https://example.com')"); err != nil {
		t.Fatal(err)
	}

	var resultNull int
	err = db.QueryRow("SELECT result is NULL FROM links WHERE scan_id = 12").Scan(&resultNull)

	if err != nil {
		t.Fatal(err)
	}

	if resultNull != 1 {
		t.Errorf("ожидали result IS NULL = 1, получили %d", resultNull)
	}
}
