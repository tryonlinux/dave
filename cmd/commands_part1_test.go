package cmd

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// Helper to capture stdout
func captureStdout(f func()) string {
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	f()

	w.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	buf.ReadFrom(r)
	return buf.String()
}

func setupCmdTest(t *testing.T) {
	// Setup DB before running tests
	tempDir, err := os.MkdirTemp("", "dave_cmd_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)

	t.Cleanup(func() {
		os.RemoveAll(tempDir)
		os.Setenv("HOME", originalHome)
		cleanupDatabase()
		db = nil
	})

	initDatabase()
}

func executeCommand(args []string) string {
	return captureStdout(func() {
		rootCmd.SetArgs(args)
		rootCmd.Execute()
	})
}

func executeRawCommand(cmdToRun *cobra.Command) string {
	return captureStdout(func() {
		// When running directly, we don't have args if we don't supply them
		cmdToRun.Run(cmdToRun, []string{})
	})
}

func TestShowCmd(t *testing.T) {
	setupCmdTest(t)

	output := executeCommand([]string{"show"})
	if !strings.Contains(output, "No debts tracked") {
		t.Errorf("Expected show cmd to print 'No debts tracked', got %v", output)
	}
}

func TestAddCmd(t *testing.T) {
	setupCmdTest(t)

	// Valid add
	output := executeCommand([]string{"add", "Card A", "1000", "15.0", "100"})
	if !strings.Contains(output, "Added Card A") {
		t.Errorf("Expected successful add message, got %v", output)
	}

	// Test errors
	errorTests := []struct {
		args        []string
		expectedErr string
	}{
		{[]string{"add", "", "1000", "15.0", "100"}, "Creditor name cannot be empty"},
		{[]string{"add", "Card B", "invalid", "15.0", "100"}, "Balance must be a positive number"},
		// Negative values will be treated as flags by cobra, so we need `--`
		{[]string{"add", "--", "Card B", "-100", "15.0", "100"}, "Balance must be a positive number"},
		{[]string{"add", "Card B", "1000", "invalid", "100"}, "APR must be a non-negative number"},
		{[]string{"add", "--", "Card B", "1000", "-5", "100"}, "APR must be a non-negative number"},
		{[]string{"add", "Card B", "1000", "15.0", "invalid"}, "Payment must be a positive number"},
		{[]string{"add", "--", "Card B", "1000", "15.0", "-10"}, "Payment must be a positive number"},
	}

	for _, tc := range errorTests {
		output := executeCommand(tc.args)
		if !strings.Contains(output, tc.expectedErr) {
			t.Errorf("Expected error '%s', got '%s'", tc.expectedErr, output)
		}
	}
}

func TestRemoveCmd(t *testing.T) {
	setupCmdTest(t)

	// Add a debt to remove
	executeCommand([]string{"add", "Card To Remove", "1000", "15.0", "100"})

	// Valid remove
	output := executeCommand([]string{"remove", "Card To Remove"})
	if !strings.Contains(output, "Removed Card To Remove") {
		t.Errorf("Expected successful remove message, got %v", output)
	}

	// Empty string remove
	output = executeCommand([]string{"remove", " "})
	if !strings.Contains(output, "Debt identifier cannot be empty") {
		t.Errorf("Expected error message for empty identifier")
	}

	// Non-existent remove
	output = executeCommand([]string{"remove", "Nonexistent"})
	if !strings.Contains(output, "Error") {
		t.Errorf("Expected error message for non-existent debt")
	}
}

func TestResetCmd(t *testing.T) {
	setupCmdTest(t)

	// Since reset requires user input ("yes"), we need to mock os.Stdin
	oldStdin := os.Stdin
	r, w, _ := os.Pipe()
	os.Stdin = r

	// Write "yes\n" to mock stdin
	w.Write([]byte("yes\n"))
	w.Close()

	output := executeRawCommand(resetCmd)

	os.Stdin = oldStdin

	if !strings.Contains(output, "All debts and payment history have been deleted") {
		t.Errorf("Expected reset confirmation, got %v", output)
	}

	// Test cancellation
	r, w, _ = os.Pipe()
	os.Stdin = r
	w.Write([]byte("no\n"))
	w.Close()

	output = executeRawCommand(resetCmd)

	os.Stdin = oldStdin

	if !strings.Contains(output, "Reset cancelled") {
		t.Errorf("Expected reset cancellation, got %v", output)
	}
}

// Ensure database errors trigger printed errors in ShowCmd
func TestShowCmd_Error(t *testing.T) {
	setupCmdTest(t)
	db.Close() // Cause error

	output := executeRawCommand(showCmd)

	if !strings.Contains(output, "Error getting settings") {
		t.Errorf("Expected error output, got %v", output)
	}
}
