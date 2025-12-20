package calculator

// CalculateMonthlyInterest calculates the interest accrued for one month
func CalculateMonthlyInterest(balance, apr float64) float64 {
	if apr == 0 {
		return 0
	}
	monthlyRate := apr / 100 / MonthsPerYear
	return balance * monthlyRate
}

// CalculateInterestPortion calculates how much of a payment goes to interest
func CalculateInterestPortion(balance, apr float64) float64 {
	return CalculateMonthlyInterest(balance, apr)
}
