package calculator

import (
	"testing"
	"time"

	"github.com/tryonlinux/dave/internal/models"
)

func TestProjectPayoffTimeline(t *testing.T) {
	debts := []models.Debt{
		{
			Creditor:        "Card A",
			OriginalBalance: 1000,
			CurrentBalance:  1000,
			APR:             12,
			MinimumPayment:  100, // 100 per month, 10 interest in month 1
		},
		{
			Creditor:        "Card B",
			OriginalBalance: 500,
			CurrentBalance:  500,
			APR:             0,
			MinimumPayment:  250, // 250 per month, paid off in 2 months
		},
		{
			Creditor:        "Card Paid Off",
			OriginalBalance: 500,
			CurrentBalance:  0,
			APR:             0,
			MinimumPayment:  50,
		},
		{
			Creditor:        "Unpayable Card",
			OriginalBalance: 1000,
			CurrentBalance:  1000,
			APR:             1200, // 100% per month = 1000 interest
			MinimumPayment:  50,  // minimum payment is less than monthly interest
		},
		{
			Creditor:        "Payable exactly Max Months",
			OriginalBalance: 100,
			CurrentBalance:  100,
			APR:             0,
			MinimumPayment:  0.1, // 0.1 per month, 1000 months > MaxProjectionMonths
		},
	}

	projections := ProjectPayoffTimeline(debts, 0)

	if len(projections) != len(debts) {
		t.Fatalf("Expected %d projections, got %d", len(debts), len(projections))
	}

	if !projections[0].Payable {
		t.Errorf("Expected Card A to be payable")
	}
	if projections[0].MonthsToPayoff == MaxProjectionMonths {
		t.Errorf("Expected Card A to be paid off before max months")
	}

	if projections[1].MonthsToPayoff != 2 {
		t.Errorf("Expected Card B months to payoff 2, got %d", projections[1].MonthsToPayoff)
	}

	if projections[2].MonthsToPayoff != 0 {
		t.Errorf("Expected Card Paid Off months to payoff 0, got %d", projections[2].MonthsToPayoff)
	}

	if projections[3].Payable {
		t.Errorf("Expected Unpayable Card to not be payable")
	}
	if projections[3].MonthsToPayoff != MaxProjectionMonths {
		t.Errorf("Expected Unpayable Card months to payoff %d, got %d", MaxProjectionMonths, projections[3].MonthsToPayoff)
	}

	// Will take > 600 months, but is technically "payable" initially because minimum payment > interest (0)
	if !projections[4].Payable {
		t.Errorf("Expected Payable exactly Max Months Card to be payable")
	}
	if projections[4].MonthsToPayoff != MaxProjectionMonths {
		t.Errorf("Expected Payable exactly Max Months Card months to payoff %d, got %d", MaxProjectionMonths, projections[4].MonthsToPayoff)
	}

	// Test snowball amount functionality
	debtsSnowball := []models.Debt{
		{
			Creditor:        "Card A",
			OriginalBalance: 1000,
			CurrentBalance:  1000,
			APR:             0,
			MinimumPayment:  100,
		},
	}

	projWithSnowball := ProjectPayoffTimeline(debtsSnowball, 900) // total 1000 per month
	if projWithSnowball[0].MonthsToPayoff != 1 {
		t.Errorf("Expected Card A with snowball to take 1 month, got %d", projWithSnowball[0].MonthsToPayoff)
	}

	// Test unpayable without snowball but payable with snowball
	debtsSnowball2 := []models.Debt{
		{
			Creditor:        "Unpayable without snowball",
			OriginalBalance: 1000,
			CurrentBalance:  1000,
			APR:             120, // 10% per month = 100 interest
			MinimumPayment:  50, // minimum payment is less than monthly interest
		},
	}
	projWithSnowball2 := ProjectPayoffTimeline(debtsSnowball2, 60) // 110 total payment, > 100 interest
	if !projWithSnowball2[0].Payable {
		t.Errorf("Expected to be payable with snowball")
	}
}

func TestCalculateDebtFreeDate(t *testing.T) {
	now := time.Now()

	// Test payable
	projectionsPayable := []DebtProjection{
		{Payable: true, MonthsToPayoff: 5},
		{Payable: true, MonthsToPayoff: 10},
	}
	debtFreeDate := CalculateDebtFreeDate(projectionsPayable)
	expectedDate := now.AddDate(0, 10, 0)
	// Check roughly same date
	if debtFreeDate.Year() != expectedDate.Year() || debtFreeDate.Month() != expectedDate.Month() {
		t.Errorf("Expected approx date %v, got %v", expectedDate, debtFreeDate)
	}

	// Test unpayable
	projectionsUnpayable := []DebtProjection{
		{Payable: true, MonthsToPayoff: 5},
		{Payable: false, MonthsToPayoff: MaxProjectionMonths},
	}
	debtFreeDateUnpayable := CalculateDebtFreeDate(projectionsUnpayable)
	expectedDateUnpayable := now.AddDate(100, 0, 0)
	if debtFreeDateUnpayable.Year() != expectedDateUnpayable.Year() || debtFreeDateUnpayable.Month() != expectedDateUnpayable.Month() {
		t.Errorf("Expected approx date %v, got %v", expectedDateUnpayable, debtFreeDateUnpayable)
	}
}
