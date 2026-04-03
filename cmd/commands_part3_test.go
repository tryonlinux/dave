package cmd

import (
	"strings"
	"testing"
)

func TestModeCmd(t *testing.T) {
	setupCmdTest(t)

	// Valid mode change
	output := executeCommand([]string{"mode", "avalanche"})
	if !strings.Contains(output, "Mode set to avalanche") {
		t.Errorf("Expected successful mode change message, got %v", output)
	}

	// Change to manual
	output = executeCommand([]string{"mode", "manual"})
	if !strings.Contains(output, "Mode set to manual") {
		t.Errorf("Expected successful mode change message to manual, got %v", output)
	}

	// Change back to snowball from manual
	output = executeCommand([]string{"mode", "snowball"})
	if !strings.Contains(output, "Mode set to snowball") {
		t.Errorf("Expected successful mode change message to snowball, got %v", output)
	}

	// Test errors
	errorTests := []struct {
		args        []string
		expectedErr string
	}{
		{[]string{"mode", "invalid"}, "Mode must be 'snowball', 'avalanche', or 'manual'"},
	}

	for _, tc := range errorTests {
		output := executeCommand(tc.args)
		if !strings.Contains(output, tc.expectedErr) {
			t.Errorf("Expected error '%s', got '%s'", tc.expectedErr, output)
		}
	}
}

func TestSnowballCmd(t *testing.T) {
	setupCmdTest(t)

	// Valid amount
	output := executeCommand([]string{"snowball", "500.50"})
	if !strings.Contains(output, "Snowball amount set to $500.50") {
		t.Errorf("Expected successful snowball message, got %v", output)
	}

	// Test errors
	errorTests := []struct {
		args        []string
		expectedErr string
	}{
		{[]string{"snowball", "invalid"}, "Amount must be a non-negative number"},
		{[]string{"snowball", "--", "-100"}, "Amount must be a non-negative number"},
	}

	for _, tc := range errorTests {
		output := executeCommand(tc.args)
		if !strings.Contains(output, tc.expectedErr) {
			t.Errorf("Expected error '%s', got '%s'", tc.expectedErr, output)
		}
	}
}

func TestPayCmd(t *testing.T) {
	setupCmdTest(t)

	executeCommand([]string{"add", "Card A", "1000", "12.0", "100"})

	// Valid payment
	output := executeCommand([]string{"pay", "Card A", "100"})
	if !strings.Contains(output, "Payment of $100.00 applied to Card A") {
		t.Errorf("Expected successful payment message, got %v", output)
	}

	// Payment with date
	output = executeCommand([]string{"pay", "Card A", "100", "2024-12-01"})
	if !strings.Contains(output, "Payment of $100.00 applied to Card A") {
		t.Errorf("Expected successful payment message with date, got %v", output)
	}

	// Payment that pays off debt
	output = executeCommand([]string{"pay", "Card A", "800"}) // Remaining balance should be exactly 800 or near it
	if !strings.Contains(output, "Debt paid off!") {
		t.Errorf("Expected debt paid off message, got %v", output)
	}

	// Test errors
	errorTests := []struct {
		args        []string
		expectedErr string
	}{
		{[]string{"pay", "", "100"}, "Debt identifier cannot be empty"},
		{[]string{"pay", "Card A", "invalid"}, "Amount must be a positive number"},
		{[]string{"pay", "--", "Card A", "-100"}, "Amount must be a positive number"},
		{[]string{"pay", "--", "Card A", "0"}, "Amount must be a positive number"},
		{[]string{"pay", "Nonexistent", "100"}, "Error: Debt 'Nonexistent' not found"},
		{[]string{"pay", "Card A", "100", "invalid-date"}, "Invalid date format"},
	}

	for _, tc := range errorTests {
		output := executeCommand(tc.args)
		if !strings.Contains(output, tc.expectedErr) {
			t.Errorf("Expected error '%s', got '%s'", tc.expectedErr, output)
		}
	}
}

func TestPayCmd_ExceedsBalance(t *testing.T) {
	setupCmdTest(t)

	executeCommand([]string{"add", "Card A", "1000", "12.0", "100"})

	output := executeCommand([]string{"pay", "Card A", "2000"})
	if !strings.Contains(output, "exceeds current balance") {
		t.Errorf("Expected exceeds balance error, got %v", output)
	}
}
