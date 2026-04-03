package display

import (
	"strings"
	"testing"
	"time"

	"github.com/tryonlinux/dave/internal/calculator"
	"github.com/tryonlinux/dave/internal/models"
)

func TestRenderDebtsTable_Empty(t *testing.T) {
	settings := &models.Settings{
		SortMode:       models.SortModeSnowball,
		SnowballAmount: 0,
	}

	result := RenderDebtsTable(nil, nil, settings)
	if !strings.Contains(result, "No debts tracked") {
		t.Errorf("Expected 'No debts tracked' message, got: %s", result)
	}
}

func TestRenderDebtsTable_WithDebts(t *testing.T) {
	settings := &models.Settings{
		SortMode:       models.SortModeSnowball,
		SnowballAmount: 100,
	}

	debts := []models.Debt{
		{
			Creditor:        "Card A",
			OriginalBalance: 1000,
			CurrentBalance:  1000,
			APR:             12,
			MinimumPayment:  100,
		},
	}

	projections := []calculator.DebtProjection{
		{
			Creditor:       "Card A",
			MonthsToPayoff: 10,
			TotalInterest:  50,
			PayoffDate:     time.Now().AddDate(0, 10, 0),
			Payable:        true,
		},
	}

	result := RenderDebtsTable(debts, projections, settings)

	// Verify headers and content
	expectedStrings := []string{
		"Card A",
		"$1,000", // Original and Current (humanize strips trailing zeros)
		"12.00%",    // APR
		"$100",   // Payment
		"$50",    // Interest
		"10",        // Months
		"TOTAL",
		"Mode: SNOWBALL",
		"Snowball Amount: $100",
		"Total Payment: $200",
	}

	for _, str := range expectedStrings {
		if !strings.Contains(result, str) {
			t.Errorf("Expected table to contain %q", str)
		}
	}
}

func TestRenderDebtsTable_Unpayable(t *testing.T) {
	settings := &models.Settings{
		SortMode:       models.SortModeSnowball,
		SnowballAmount: 0,
	}

	debts := []models.Debt{
		{
			Creditor:        "Card B",
			OriginalBalance: 5000,
			CurrentBalance:  5000,
			APR:             20,
			MinimumPayment:  50,
		},
	}

	projections := []calculator.DebtProjection{
		{
			Creditor:       "Card B",
			MonthsToPayoff: 600,
			TotalInterest:  0,
			PayoffDate:     time.Now().AddDate(0, 600, 0),
			Payable:        false,
		},
	}

	result := RenderDebtsTable(debts, projections, settings)

	// Unpayable should show infinity
	expectedStrings := []string{
		"∞",
		"Never", // Payoff column usually formats unpayable this way depending on implementation
		"Some debts are unpayable",
	}

	for _, str := range expectedStrings {
		if !strings.Contains(result, str) {
			t.Errorf("Expected table to contain %q", str)
		}
	}
}
