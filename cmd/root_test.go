package cmd

import (
	"os"
	"testing"
)

func TestRootCmdExecution(t *testing.T) {
	// Setup a temporary environment so initDatabase doesn't pollute real $HOME
	tempDir, err := os.MkdirTemp("", "dave_root_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	// We can manually trigger initDatabase to test it
	initDatabase()

	currentDB := GetDB()
	if currentDB == nil {
		t.Fatalf("Expected db to be initialized")
	}

	// Verify we can run rootCmd with "show" which is default
	// Let's execute without args. We should redirect output if we want to check it,
	// but just checking it doesn't panic is good for coverage.
	rootCmd.SetArgs([]string{})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("rootCmd.Execute() failed: %v", err)
	}

	// Test cleanup
	cleanupDatabase()

	// Should be safe to call again or on nil
	db = nil
	cleanupDatabase()
}

func TestExecute_Success(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "dave_root_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	// Since Execute() calls os.Exit(1) on error, we just test the success path
	rootCmd.SetArgs([]string{"--help"})
	Execute() // should not exit because help doesn't error
}

// We simulate closed db error path
func TestCleanupDatabase_Error(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "dave_root_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	initDatabase()
	// Close it so second close errors
	db.Close()

	// Should print a warning but not crash
	cleanupDatabase()
	db = nil
}
