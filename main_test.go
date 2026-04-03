package main

import (
	"os"
	"testing"
)

// To actually get coverage for main() we need to call it directly in the same process
func TestMainFunc(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "dave_main_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	// Mock args to prevent executing the default action.
	// We pass --help so it exits cleanly after parsing arguments.
	oldArgs := os.Args
	os.Args = []string{"dave", "--help"}
	defer func() { os.Args = oldArgs }()

	main()
}
