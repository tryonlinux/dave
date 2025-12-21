package display

import (
	"fmt"
	"testing"
)

func TestFormatCurrencyAddsCommas(t *testing.T) {
	tests := []struct {
		amount float64
		want   string
	}{
		{1234.56, "$1,234.56"},
		{9876543.2, "$9,876,543.20"},
		{-1200.5, "-$1,200.50"},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%v", tt.amount), func(t *testing.T) {
			if got := FormatCurrency(tt.amount); got != tt.want {
				t.Fatalf("FormatCurrency(%v) = %q, want %q", tt.amount, got, tt.want)
			}
		})
	}
}
