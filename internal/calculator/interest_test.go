package calculator

import (
	"math"
	"testing"
)

const floatTolerance = 0.0001

func TestCalculateMonthlyInterest(t *testing.T) {
	tests := []struct {
		name     string
		balance  float64
		apr      float64
		expected float64
	}{
		{
			name:     "zero apr",
			balance:  1000,
			apr:      0,
			expected: 0,
		},
		{
			name:     "positive apr",
			balance:  1200,
			apr:      12, // 1% per month
			expected: 12, // 1200 * 0.01 = 12
		},
		{
			name:     "zero balance",
			balance:  0,
			apr:      12,
			expected: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := CalculateMonthlyInterest(tc.balance, tc.apr)
			if math.Abs(result-tc.expected) > floatTolerance {
				t.Errorf("Expected %v, got %v", tc.expected, result)
			}
		})
	}
}

func TestCalculateInterestPortion(t *testing.T) {
	tests := []struct {
		name     string
		balance  float64
		apr      float64
		expected float64
	}{
		{
			name:     "positive apr",
			balance:  1200,
			apr:      12,
			expected: 12,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := CalculateInterestPortion(tc.balance, tc.apr)
			if math.Abs(result-tc.expected) > floatTolerance {
				t.Errorf("Expected %v, got %v", tc.expected, result)
			}
		})
	}
}
