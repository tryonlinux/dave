package calculator

import (
	"math"
	"time"

	"github.com/tryonlinux/dave/internal/models"
)

const (
	// MaxProjectionMonths is the maximum number of months to project (50 years)
	MaxProjectionMonths = 600
	// FloatingPointTolerance is the threshold for considering a balance as zero
	FloatingPointTolerance = 0.01
	// MonthsPerYear is the number of months in a year
	MonthsPerYear = 12
)

// DebtProjection contains the calculated payoff information for a debt
type DebtProjection struct {
	Creditor       string
	MonthsToPayoff int
	TotalInterest  float64
	PayoffDate     time.Time
	Payable        bool // false if payment < monthly interest
}

// ProjectPayoffTimeline calculates payoff projections for all debts
func ProjectPayoffTimeline(debts []models.Debt, snowballAmount float64) []DebtProjection {
	// Create working copies of debts
	workingDebts := make([]debtState, len(debts))
	for i, debt := range debts {
		workingDebts[i] = debtState{
			Debt:          debt,
			Balance:       debt.CurrentBalance,
			InterestPaid:  0,
			MonthsPaid:    0,
			IsPaidOff:     debt.CurrentBalance <= 0,
		}
	}

	currentSnowball := snowballAmount

	// Simulate monthly payments
	for month := 1; month <= MaxProjectionMonths; month++ {
		allPaidOff := true

		// Step 1: Apply monthly interest to all active debts
		for i := range workingDebts {
			if !workingDebts[i].IsPaidOff {
				interest := CalculateMonthlyInterest(workingDebts[i].Balance, workingDebts[i].Debt.APR)
				workingDebts[i].Balance += interest
				workingDebts[i].InterestPaid += interest
				allPaidOff = false
			}
		}

		if allPaidOff {
			break
		}

		// Step 2: Apply minimum payments to all active debts
		for i := range workingDebts {
			if !workingDebts[i].IsPaidOff {
				payment := math.Min(workingDebts[i].Debt.MinimumPayment, workingDebts[i].Balance)
				workingDebts[i].Balance -= payment

				if workingDebts[i].Balance <= FloatingPointTolerance {
					workingDebts[i].Balance = 0
					workingDebts[i].IsPaidOff = true
					workingDebts[i].MonthsPaid = month
					// Add freed minimum payment to snowball
					currentSnowball += workingDebts[i].Debt.MinimumPayment
				}
			}
		}

		// Step 3: Apply snowball amount to highest priority unpaid debt
		if currentSnowball > 0 {
			for i := range workingDebts {
				if !workingDebts[i].IsPaidOff {
					extraPayment := math.Min(currentSnowball, workingDebts[i].Balance)
					workingDebts[i].Balance -= extraPayment

					if workingDebts[i].Balance <= FloatingPointTolerance {
						workingDebts[i].Balance = 0
						workingDebts[i].IsPaidOff = true
						workingDebts[i].MonthsPaid = month
						// Add freed minimum payment to snowball
						currentSnowball += workingDebts[i].Debt.MinimumPayment
					}
					break // Only apply to first unpaid debt
				}
			}
		}
	}

	// Build projection results
	projections := make([]DebtProjection, len(debts))
	for i, ws := range workingDebts {
		payable := true
		monthsToPayoff := ws.MonthsPaid

		// Check if debt is payable (minimum payment > monthly interest)
		if !ws.IsPaidOff {
			monthlyInterest := CalculateMonthlyInterest(ws.Debt.CurrentBalance, ws.Debt.APR)
			if ws.Debt.MinimumPayment+snowballAmount <= monthlyInterest {
				payable = false
				monthsToPayoff = MaxProjectionMonths
			} else {
				monthsToPayoff = MaxProjectionMonths
			}
		}

		payoffDate := time.Now().AddDate(0, monthsToPayoff, 0)

		projections[i] = DebtProjection{
			Creditor:       ws.Debt.Creditor,
			MonthsToPayoff: monthsToPayoff,
			TotalInterest:  ws.InterestPaid,
			PayoffDate:     payoffDate,
			Payable:        payable,
		}
	}

	return projections
}

// CalculateDebtFreeDate returns the date when all debts will be paid off
func CalculateDebtFreeDate(projections []DebtProjection) time.Time {
	maxMonths := 0
	payable := true

	for _, proj := range projections {
		if !proj.Payable {
			payable = false
			break
		}
		if proj.MonthsToPayoff > maxMonths {
			maxMonths = proj.MonthsToPayoff
		}
	}

	if !payable {
		// Return a far future date if any debt is unpayable
		return time.Now().AddDate(100, 0, 0)
	}

	return time.Now().AddDate(0, maxMonths, 0)
}

// debtState tracks the state of a debt during simulation
type debtState struct {
	Debt         models.Debt
	Balance      float64
	InterestPaid float64
	MonthsPaid   int
	IsPaidOff    bool
}
