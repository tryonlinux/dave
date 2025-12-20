package config

import (
	"os"
	"path/filepath"
)

// GetDatabasePath returns the path to the SQLite database file.
// Creates the ~/.dave directory if it doesn't exist.
func GetDatabasePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	daveDir := filepath.Join(homeDir, ".dave")

	// Create .dave directory if it doesn't exist
	if err := os.MkdirAll(daveDir, 0755); err != nil {
		return "", err
	}

	return filepath.Join(daveDir, "debts.db"), nil
}
