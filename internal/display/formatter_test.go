package display

import (
	"testing"
	"time"
)

func TestFormatCurrency(t *testing.T) {
	tests := []struct {
		name     string
		amount   float64
		expected string
	}{
		{"positive", 1234.56, "$1,234.56"},
		{"negative", -1234.56, "-$1,234.56"},
		// humanize.CommafWithDigits strips trailing zeros for whole numbers:
		{"zero", 0, "$0"},
		{"large", 1000000, "$1,000,000"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := FormatCurrency(tc.amount)
			if result != tc.expected {
				t.Errorf("Expected %s, got %s", tc.expected, result)
			}
		})
	}
}

func TestFormatPercent(t *testing.T) {
	tests := []struct {
		name     string
		rate     float64
		expected string
	}{
		{"normal", 12.5, "12.50%"},
		{"zero", 0, "0.00%"},
		{"high", 100, "100.00%"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := FormatPercent(tc.rate)
			if result != tc.expected {
				t.Errorf("Expected %s, got %s", tc.expected, result)
			}
		})
	}
}

func TestFormatDate(t *testing.T) {
	date := time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC)
	expected := "Jan 2026"

	result := FormatDate(date)
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestFormatMonths(t *testing.T) {
	tests := []struct {
		name     string
		months   int
		payable  bool
		expected string
	}{
		{"payable", 15, true, "15"},
		{"unpayable", 15, false, "∞"},
		{"zero", 0, true, "0"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := FormatMonths(tc.months, tc.payable)
			if result != tc.expected {
				t.Errorf("Expected %s, got %s", tc.expected, result)
			}
		})
	}
}

func TestFormatYears(t *testing.T) {
	tests := []struct {
		name     string
		months   int
		expected string
	}{
		{"months only", 5, "5 mo"},
		{"years only", 24, "2 yr"},
		{"years and months", 27, "2 yr 3 mo"},
		{"zero", 0, "0 mo"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := FormatYears(tc.months)
			if result != tc.expected {
				t.Errorf("Expected %s, got %s", tc.expected, result)
			}
		})
	}
}
