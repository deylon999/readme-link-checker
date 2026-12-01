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

func TestCreateScan(t *testing.T) {
	path := filepath.Join(t.TempDir(), "linkcheck.db")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	scanID, err := CreateScan(db, "README.md", []string{
		"https://example.com/a",
		"https://example.com/b",
	})

	if err != nil {
		t.Fatalf("не удалось создать запись, получили: %v", err)
	}

	var count int64
	err = db.QueryRow("SELECT COUNT(*) FROM links WHERE scan_id = (?)", scanID).Scan(&count)
	if err != nil {
		t.Fatalf("не удалось посчитать ссылки: %v", err)
	}

	if count != 2 {
		t.Fatalf("ожидали 2 ссылки, получили %d", count)
	}
}

func TestCreateScanRollsBackOnLinkInsertError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "linkcheck.db")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec("DROP TABLE links")
	if err != nil {
		t.Fatalf("не удалось удалить таблицу links: %v", err)
	}

	_, err = CreateScan(db, "README.md", []string{
		"https://example.com/a",
	})

	if err == nil {
		t.Fatalf("ожидали ошибку при записи ссылки, получили nil")
	}

	var count int64
	err = db.QueryRow("SELECT COUNT(*) FROM scans WHERE filename = (?)", "README.md").Scan(&count)
	if err != nil {
		t.Fatalf("не удалось посчитать проверки: %v", err)
	}

	if count != 0 {
		t.Fatalf("после отката ожидали 0 проверок, получили %d", count)
	}
}
