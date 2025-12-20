package tests

import (
	"math"
	"testing"
	"time"

	"github.com/tryonlinux/dave/internal/calculator"
	"github.com/tryonlinux/dave/internal/models"
)

func TestCalculateMonthlyInterest(t *testing.T) {
	tests := []struct {
		name     string
		balance  float64
		apr      float64
		expected float64
	}{
		{
			name:     "Standard credit card rate",
			balance:  1000.00,
			apr:      18.5,
			expected: 15.42, // 1000 * (18.5/100/12) = 15.416...
		},
		{
			name:     "Zero interest",
			balance:  5000.00,
			apr:      0.0,
			expected: 0.0,
		},
		{
			name:     "Low interest rate",
			balance:  10000.00,
			apr:      3.5,
			expected: 29.17, // 10000 * (3.5/100/12) = 29.166...
		},
		{
			name:     "High balance, high rate",
			balance:  25000.00,
			apr:      24.99,
			expected: 520.63, // 25000 * (24.99/100/12) = 520.625
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculator.CalculateMonthlyInterest(tt.balance, tt.apr)
			if math.Abs(result-tt.expected) > 0.01 {
				t.Errorf("CalculateMonthlyInterest(%v, %v) = %v, want %v",
					tt.balance, tt.apr, result, tt.expected)
			}
		})
	}
}

func TestProjectPayoffTimeline_SingleDebt(t *testing.T) {
	debt := models.Debt{
		ID:              1,
		Creditor:        "Credit Card",
		OriginalBalance: 5000.00,
		CurrentBalance:  5000.00,
		APR:             18.5,
		MinimumPayment:  150.00,
	}

	debts := []models.Debt{debt}

	t.Run("No snowball amount", func(t *testing.T) {
		projections := calculator.ProjectPayoffTimeline(debts, 0.0)

		if len(projections) != 1 {
			t.Fatalf("Expected 1 projection, got %d", len(projections))
		}

		proj := projections[0]

		// With $150/month payment on $5000 at 18.5%, should take around 48 months
		if proj.MonthsToPayoff < 40 || proj.MonthsToPayoff > 55 {
			t.Errorf("Expected ~48 months to payoff, got %d", proj.MonthsToPayoff)
		}

		// Should be payable
		if !proj.Payable {
			t.Error("Debt should be payable")
		}

		// Should have significant interest (around $2000+)
		if proj.TotalInterest < 1800 || proj.TotalInterest > 2300 {
			t.Errorf("Expected interest around $2000, got $%.2f", proj.TotalInterest)
		}
	})

	t.Run("With snowball amount", func(t *testing.T) {
		projections := calculator.ProjectPayoffTimeline(debts, 500.0)

		proj := projections[0]

		// With $650/month payment ($150 + $500), should pay off much faster
		if proj.MonthsToPayoff < 8 || proj.MonthsToPayoff > 12 {
			t.Errorf("Expected ~9 months to payoff with snowball, got %d", proj.MonthsToPayoff)
		}

		// Interest should be much lower
		if proj.TotalInterest < 300 || proj.TotalInterest > 500 {
			t.Errorf("Expected interest around $400, got $%.2f", proj.TotalInterest)
		}
	})

	t.Run("Unpayable debt (payment < interest)", func(t *testing.T) {
		unpayableDebt := models.Debt{
			ID:              1,
			Creditor:        "High Interest",
			OriginalBalance: 10000.00,
			CurrentBalance:  10000.00,
			APR:             25.0,
			MinimumPayment:  50.00, // Only $50/month on $10k at 25% - won't cover interest
		}

		projections := calculator.ProjectPayoffTimeline([]models.Debt{unpayableDebt}, 0.0)

		proj := projections[0]

		// Should be marked as unpayable
		if proj.Payable {
			t.Error("Debt should be unpayable when payment < monthly interest")
		}
	})
}

func TestProjectPayoffTimeline_MultipleDebts_Snowball(t *testing.T) {
	debts := []models.Debt{
		{
			ID:              1,
			Creditor:        "Small Card",
			OriginalBalance: 1000.00,
			CurrentBalance:  1000.00,
			APR:             18.0,
			MinimumPayment:  50.00,
		},
		{
			ID:              2,
			Creditor:        "Medium Card",
			OriginalBalance: 3000.00,
			CurrentBalance:  3000.00,
			APR:             15.0,
			MinimumPayment:  100.00,
		},
		{
			ID:              3,
			Creditor:        "Large Card",
			OriginalBalance: 8000.00,
			CurrentBalance:  8000.00,
			APR:             12.0,
			MinimumPayment:  200.00,
		},
	}

	snowballAmount := 400.0

	projections := calculator.ProjectPayoffTimeline(debts, snowballAmount)

	if len(projections) != 3 {
		t.Fatalf("Expected 3 projections, got %d", len(projections))
	}

	// First debt (smallest) should pay off first
	if projections[0].MonthsToPayoff >= projections[1].MonthsToPayoff {
		t.Error("Smallest debt should pay off before medium debt in snowball method")
	}

	// Medium debt should pay off before large debt
	if projections[1].MonthsToPayoff >= projections[2].MonthsToPayoff {
		t.Error("Medium debt should pay off before large debt")
	}

	// All debts should be payable
	for i, proj := range projections {
		if !proj.Payable {
			t.Errorf("Debt %d should be payable", i)
		}
	}
}

func TestCalculateDebtFreeDate(t *testing.T) {
	now := time.Now()

	t.Run("All debts payable", func(t *testing.T) {
		projections := []calculator.DebtProjection{
			{MonthsToPayoff: 12, Payable: true},
			{MonthsToPayoff: 24, Payable: true},
			{MonthsToPayoff: 36, Payable: true},
		}

		debtFreeDate := calculator.CalculateDebtFreeDate(projections)

		// Should be 36 months from now (max of all debts)
		expectedDate := now.AddDate(0, 36, 0)

		// Allow 1 day tolerance
		diff := debtFreeDate.Sub(expectedDate)
		if math.Abs(diff.Hours()) > 24 {
			t.Errorf("Expected debt free date around %v, got %v", expectedDate, debtFreeDate)
		}
	})

	t.Run("One unpayable debt", func(t *testing.T) {
		projections := []calculator.DebtProjection{
			{MonthsToPayoff: 12, Payable: true},
			{MonthsToPayoff: 600, Payable: false},
		}

		debtFreeDate := calculator.CalculateDebtFreeDate(projections)

		// Should be far in the future (100 years)
		yearsDiff := debtFreeDate.Year() - now.Year()
		if yearsDiff < 50 {
			t.Error("Unpayable debt should result in far future date")
		}
	})
}

func TestProjectPayoffTimeline_ZeroInterest(t *testing.T) {
	debt := models.Debt{
		ID:              1,
		Creditor:        "0% Promo Card",
		OriginalBalance: 3000.00,
		CurrentBalance:  3000.00,
		APR:             0.0,
		MinimumPayment:  100.00,
	}

	projections := calculator.ProjectPayoffTimeline([]models.Debt{debt}, 0.0)

	proj := projections[0]

	// Should take exactly 30 months (3000 / 100)
	if proj.MonthsToPayoff != 30 {
		t.Errorf("Expected exactly 30 months for 0%% interest, got %d", proj.MonthsToPayoff)
	}

	// Should have zero interest
	if proj.TotalInterest != 0.0 {
		t.Errorf("Expected zero interest, got $%.2f", proj.TotalInterest)
	}

	// Should be payable
	if !proj.Payable {
		t.Error("0% debt with payment should be payable")
	}
}

func TestProjectPayoffTimeline_CascadingSnowball(t *testing.T) {
	// Test that when first debt is paid off, its payment gets added to snowball
	debts := []models.Debt{
		{
			ID:              1,
			Creditor:        "Quick Pay",
			OriginalBalance: 500.00,
			CurrentBalance:  500.00,
			APR:             10.0,
			MinimumPayment:  100.00,
		},
		{
			ID:              2,
			Creditor:        "Slower Pay",
			OriginalBalance: 5000.00,
			CurrentBalance:  5000.00,
			APR:             12.0,
			MinimumPayment:  150.00,
		},
	}

	snowballAmount := 200.0

	projections := calculator.ProjectPayoffTimeline(debts, snowballAmount)

	// First debt should pay off very quickly (500 / (100 + 200) ≈ 2 months with interest)
	if projections[0].MonthsToPayoff > 3 {
		t.Errorf("First debt should pay off in ~2 months, got %d", projections[0].MonthsToPayoff)
	}

	// Second debt should benefit from cascading snowball
	// After first debt pays off, snowball becomes 200 + 100 = 300
	// So second debt gets 150 (minimum) + 300 (snowball) = 450/month
	// This should significantly reduce payoff time compared to just 150 + 200 = 350/month

	// Without cascading: 5000 at 12% with 350/month ≈ 16-17 months
	// With cascading (300 snowball after month 2): should be faster
	if projections[1].MonthsToPayoff > 15 {
		t.Errorf("Second debt should benefit from cascading snowball, got %d months", projections[1].MonthsToPayoff)
	}
}
