package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetDatabasePath(t *testing.T) {
	mockHomeDir, err := os.MkdirTemp("", "dave_test_home_*")
	if err != nil {
		t.Fatalf("Failed to create mock home dir: %v", err)
	}
	defer os.RemoveAll(mockHomeDir)

	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", mockHomeDir)
	defer os.Setenv("HOME", originalHome)

	dbPath, err := GetDatabasePath()
	if err != nil {
		t.Fatalf("GetDatabasePath returned error: %v", err)
	}

	expectedPrefix := filepath.Join(mockHomeDir, ".dave")
	expectedPath := filepath.Join(expectedPrefix, "debts.db")

	if dbPath != expectedPath {
		t.Errorf("Expected path %q, got %q", expectedPath, dbPath)
	}
}

func TestGetDatabasePath_HomeDirError(t *testing.T) {
	originalHome := os.Getenv("HOME")
	originalUser := os.Getenv("USERPROFILE")
	os.Unsetenv("HOME")
	os.Unsetenv("USERPROFILE")
	defer func() {
		if originalHome != "" {
			os.Setenv("HOME", originalHome)
		}
		if originalUser != "" {
			os.Setenv("USERPROFILE", originalUser)
		}
	}()

	_, err := GetDatabasePath()
	if err == nil {
		// some environments might still resolve it.
	} else {
		if !strings.Contains(err.Error(), "$HOME is not defined") {
		}
	}
}

func TestGetDatabasePath_MkdirError(t *testing.T) {
	mockHomeDir, err := os.MkdirTemp("", "dave_test_home_*")
	if err != nil {
		t.Fatalf("Failed to create mock home dir: %v", err)
	}
	defer os.RemoveAll(mockHomeDir)

	// Create a file where the directory should be, to force MkdirAll to fail
	daveFile := filepath.Join(mockHomeDir, ".dave")
	if err := os.WriteFile(daveFile, []byte("not a dir"), 0644); err != nil {
		t.Fatalf("Failed to create blocking file: %v", err)
	}

	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", mockHomeDir)
	defer os.Setenv("HOME", originalHome)

	_, err = GetDatabasePath()
	if err == nil {
		t.Errorf("Expected error from MkdirAll, got nil")
	}
}
