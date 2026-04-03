package cmd

import (
	"strings"
	"testing"
)

func TestAdjustAmountCmd(t *testing.T) {
	setupCmdTest(t)

	// Add debt first
	executeCommand([]string{"add", "Card A", "1000", "15.0", "100"})

	// Valid adjust
	output := executeCommand([]string{"adjust-amount", "Card A", "1200"})
	if !strings.Contains(output, "Updated Card A balance to $1200.00") {
		t.Errorf("Expected successful adjustment message, got %v", output)
	}

	// Test errors
	errorTests := []struct {
		args        []string
		expectedErr string
	}{
		{[]string{"adjust-amount", "", "1200"}, "Debt identifier cannot be empty"},
		{[]string{"adjust-amount", "Card A", "invalid"}, "Amount must be a non-negative number"},
		{[]string{"adjust-amount", "--", "Card A", "-100"}, "Amount must be a non-negative number"},
		{[]string{"adjust-amount", "Nonexistent", "1200"}, "Error"},
	}

	for _, tc := range errorTests {
		output := executeCommand(tc.args)
		if !strings.Contains(output, tc.expectedErr) {
			t.Errorf("Expected error '%s', got '%s'", tc.expectedErr, output)
		}
	}
}

func TestAdjustRateCmd(t *testing.T) {
	setupCmdTest(t)

	executeCommand([]string{"add", "Card A", "1000", "15.0", "100"})

	// Valid adjust
	output := executeCommand([]string{"adjust-rate", "Card A", "12.5"})
	if !strings.Contains(output, "Updated Card A rate to 12.50%") {
		t.Errorf("Expected successful adjustment message, got %v", output)
	}

	// Test errors
	errorTests := []struct {
		args        []string
		expectedErr string
	}{
		{[]string{"adjust-rate", "", "12.5"}, "Debt identifier cannot be empty"},
		{[]string{"adjust-rate", "Card A", "invalid"}, "Rate must be a non-negative number"},
		{[]string{"adjust-rate", "--", "Card A", "-5"}, "Rate must be a non-negative number"},
		{[]string{"adjust-rate", "Nonexistent", "12.5"}, "Error"},
	}

	for _, tc := range errorTests {
		output := executeCommand(tc.args)
		if !strings.Contains(output, tc.expectedErr) {
			t.Errorf("Expected error '%s', got '%s'", tc.expectedErr, output)
		}
	}
}

func TestAdjustOrderCmd(t *testing.T) {
	setupCmdTest(t)

	executeCommand([]string{"add", "Card A", "1000", "15.0", "100"})

	// Not in manual mode initially
	output := executeCommand([]string{"adjust-order", "Card A", "1"})
	if !strings.Contains(output, "adjust-order only works in manual sort mode") {
		t.Errorf("Expected manual mode error, got %v", output)
	}

	// Switch to manual mode
	executeCommand([]string{"mode", "manual"})

	// Valid adjust
	output = executeCommand([]string{"adjust-order", "Card A", "5"})
	if !strings.Contains(output, "Updated Card A order to 5") {
		t.Errorf("Expected successful adjustment message, got %v", output)
	}

	// Test errors
	errorTests := []struct {
		args        []string
		expectedErr string
	}{
		{[]string{"adjust-order", "", "1"}, "Debt identifier cannot be empty"},
		{[]string{"adjust-order", "Card A", "invalid"}, "Order must be a positive integer"},
		{[]string{"adjust-order", "--", "Card A", "0"}, "Order must be a positive integer"},
		{[]string{"adjust-order", "--", "Card A", "-1"}, "Order must be a positive integer"},
		{[]string{"adjust-order", "Nonexistent", "1"}, "Error"},
	}

	for _, tc := range errorTests {
		output := executeCommand(tc.args)
		if !strings.Contains(output, tc.expectedErr) {
			t.Errorf("Expected error '%s', got '%s'", tc.expectedErr, output)
		}
	}
}
