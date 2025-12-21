package display

import (
	"fmt"
	"strings"
	"time"
)

// FormatCurrency formats a float as currency with comma separators
func FormatCurrency(amount float64) string {
	sign := ""
	if amount < 0 {
		sign = "-"
		amount = -amount
	}

	formatted := fmt.Sprintf("%.2f", amount)
	parts := strings.Split(formatted, ".")
	intPart := parts[0]
	decimalPart := parts[1]

	var withCommas strings.Builder
	for i, digit := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			withCommas.WriteByte(',')
		}
		withCommas.WriteRune(digit)
	}

	return fmt.Sprintf("%s$%s.%s", sign, withCommas.String(), decimalPart)
}

// FormatPercent formats a float as a percentage
func FormatPercent(rate float64) string {
	return fmt.Sprintf("%.2f%%", rate)
}

// FormatDate formats a date as "Mon YYYY" (e.g., "Jan 2026")
func FormatDate(date time.Time) string {
	return date.Format("Jan 2006")
}

// FormatMonths formats months as a string, or "∞" if unpayable
func FormatMonths(months int, payable bool) string {
	if !payable {
		return "∞"
	}
	return fmt.Sprintf("%d", months)
}

// FormatYears formats months as years and months
func FormatYears(months int) string {
	years := months / 12
	remainingMonths := months % 12

	if years == 0 {
		return fmt.Sprintf("%d mo", months)
	} else if remainingMonths == 0 {
		return fmt.Sprintf("%d yr", years)
	}
	return fmt.Sprintf("%d yr %d mo", years, remainingMonths)
}
