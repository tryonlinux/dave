package models

import (
	"testing"
)

func TestGetAndSetSettings(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Test default settings
	settings, err := GetSettings(db)
	if err != nil {
		t.Fatalf("Failed to get settings: %v", err)
	}
	if settings.SortMode != SortModeSnowball {
		t.Errorf("Expected default sort_mode to be 'snowball', got '%s'", settings.SortMode)
	}
	if settings.SnowballAmount != 0.0 {
		t.Errorf("Expected default snowball_amount to be 0.0, got %v", settings.SnowballAmount)
	}

	// Test SetSortMode
	err = SetSortMode(db, SortModeAvalanche)
	if err != nil {
		t.Fatalf("Failed to set sort mode: %v", err)
	}

	settings, _ = GetSettings(db)
	if settings.SortMode != SortModeAvalanche {
		t.Errorf("Expected sort_mode to be 'avalanche', got '%s'", settings.SortMode)
	}

	// Test SetSnowballAmount
	err = SetSnowballAmount(db, 500.50)
	if err != nil {
		t.Fatalf("Failed to set snowball amount: %v", err)
	}

	settings, _ = GetSettings(db)
	if settings.SnowballAmount != 500.50 {
		t.Errorf("Expected snowball_amount to be 500.50, got %v", settings.SnowballAmount)
	}
}

func TestGetSettings_MissingSortMode(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Delete sort mode
	db.Exec("DELETE FROM settings WHERE key = 'sort_mode'")

	_, err := GetSettings(db)
	if err == nil {
		t.Errorf("Expected error when sort_mode is missing")
	}
}

func TestGetSettings_MissingSnowballAmount(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Delete snowball amount
	db.Exec("DELETE FROM settings WHERE key = 'snowball_amount'")

	_, err := GetSettings(db)
	if err == nil {
		t.Errorf("Expected error when snowball_amount is missing")
	}
}

func TestGetSettings_InvalidSnowballAmount(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Set invalid snowball amount
	db.Exec("UPDATE settings SET value = 'not-a-number' WHERE key = 'snowball_amount'")

	_, err := GetSettings(db)
	if err == nil {
		t.Errorf("Expected error when snowball_amount is not a number")
	}
}

func TestSetSortMode_Error(t *testing.T) {
	db := setupTestDB(t)
	db.Close()
	err := SetSortMode(db, SortModeSnowball)
	if err == nil {
		t.Errorf("Expected error on closed DB")
	}
}

func TestSetSnowballAmount_Error(t *testing.T) {
	db := setupTestDB(t)
	db.Close()
	err := SetSnowballAmount(db, 100)
	if err == nil {
		t.Errorf("Expected error on closed DB")
	}
}
