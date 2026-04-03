package database

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestInitializeSchema(t *testing.T) {
	// Create an in-memory database for testing the schema
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open in-memory db: %v", err)
	}
	defer sqlDB.Close()

	db := &DB{sqlDB}

	err = InitializeSchema(db)
	if err != nil {
		t.Fatalf("InitializeSchema failed: %v", err)
	}

	// Verify tables are created
	tables := []string{"debts", "payments", "settings"}
	for _, table := range tables {
		var name string
		err := db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)
		if err != nil {
			t.Errorf("Table %s was not created: %v", table, err)
		}
	}

	// Verify default settings are inserted
	var sortMode string
	err = db.QueryRow("SELECT value FROM settings WHERE key='sort_mode'").Scan(&sortMode)
	if err != nil {
		t.Errorf("Failed to retrieve default sort_mode: %v", err)
	}
	if sortMode != "snowball" {
		t.Errorf("Expected default sort_mode to be 'snowball', got '%s'", sortMode)
	}

	var snowballAmount string
	err = db.QueryRow("SELECT value FROM settings WHERE key='snowball_amount'").Scan(&snowballAmount)
	if err != nil {
		t.Errorf("Failed to retrieve default snowball_amount: %v", err)
	}
	if snowballAmount != "0.00" {
		t.Errorf("Expected default snowball_amount to be '0.00', got '%s'", snowballAmount)
	}
}

func TestInitializeSchema_Idempotency(t *testing.T) {
	// Should be able to call InitializeSchema multiple times without errors (IF NOT EXISTS)
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open in-memory db: %v", err)
	}
	defer sqlDB.Close()

	db := &DB{sqlDB}

	if err := InitializeSchema(db); err != nil {
		t.Fatalf("First InitializeSchema failed: %v", err)
	}

	if err := InitializeSchema(db); err != nil {
		t.Fatalf("Second InitializeSchema failed: %v", err)
	}
}

func TestInitializeSchema_Error(t *testing.T) {
	// Test error when executing schema or default settings
	// We can close the DB to simulate an execution error
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open in-memory db: %v", err)
	}

	db := &DB{sqlDB}

	// Close it right away so any Exec fails
	sqlDB.Close()

	err = InitializeSchema(db)
	if err == nil {
		t.Fatalf("Expected InitializeSchema to fail on closed DB")
	}
}

func TestInitializeSchema_ErrorSecondStep(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open in-memory db: %v", err)
	}

	db := &DB{sqlDB}

	// Wait, we need the first step to succeed, but the second to fail.
	// This can be done by creating a trigger that aborts the second insert.
	// First init
	err = InitializeSchema(db)
	if err != nil {
		t.Fatalf("Init schema failed: %v", err)
	}

	// Now we can create a trigger that raises an error when settings are inserted,
	// but schema execution (first step) is just "CREATE TABLE IF NOT EXISTS", which will succeed.
	_, err = db.Exec("CREATE TRIGGER prevent_insert BEFORE INSERT ON settings BEGIN SELECT RAISE(ABORT, 'insert failed'); END;")
	if err != nil {
		t.Fatalf("Failed to create trigger: %v", err)
	}

	// When InitializeSchema runs again, the schema execution will pass (they already exist),
	// but the insert of defaultSettings will fail because of the trigger.
	err = InitializeSchema(db)
	if err == nil {
		t.Fatalf("Expected InitializeSchema to fail on second step")
	}
	db.Close()
}
