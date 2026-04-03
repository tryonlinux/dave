package database

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenAndClose(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "dave_db_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}

	if db == nil {
		t.Fatalf("Expected db object, got nil")
	}

	if err := db.Close(); err != nil {
		t.Fatalf("Failed to close database: %v", err)
	}
}

func TestOpen_InvalidPath(t *testing.T) {
	// sqlite open might not fail immediately on an invalid path until you try to use it
	// or it might fail if the path is a directory
	tempDir, err := os.MkdirTemp("", "dave_db_test_dir_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Open using the directory path instead of a file
	db, err := Open(tempDir)
	if err == nil {
		db.Close()
		t.Fatalf("Expected error opening database on a directory path, got nil")
	}
}

func TestOpen_SqlOpenError(t *testing.T) {
	// sql.Open("sqlite", ...) only fails if the driver is not found.
	// Since we import the driver, it will always succeed unless we use an invalid driver name,
	// which is hardcoded. So covering sql.Open error return is tricky without mocking.
}
