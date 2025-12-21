package display

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/tryonlinux/dave/internal/calculator"
	"github.com/tryonlinux/dave/internal/models"
)

const asciiArt = `
 ██████╗  █████╗ ██╗   ██╗███████╗
 ██╔══██╗██╔══██╗██║   ██║██╔════╝
 ██║  ██║███████║██║   ██║█████╗
 ██║  ██║██╔══██║╚██╗ ██╔╝██╔══╝
 ██████╔╝██║  ██║ ╚████╔╝ ███████╗
 ╚═════╝ ╚═╝  ╚═╝  ╚═══╝  ╚══════╝
 Debt Tracker & Payoff Calculator
`

// RenderDebtsTable creates a formatted table of debts with projections
func RenderDebtsTable(debts []models.Debt, projections []calculator.DebtProjection, settings *models.Settings) string {
	if len(debts) == 0 {
		return asciiArt + "\n\nNo debts tracked. Add one with: dave add <creditor> <balance> <rate> <payment>"
	}

	// Start with ASCII art
	var output strings.Builder
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Bold(true)
	output.WriteString(titleStyle.Render(asciiArt))
	output.WriteString("\n")

	// Calculate debt-free date
	debtFreeDate := calculator.CalculateDebtFreeDate(projections)
	allPayable := true
	for _, proj := range projections {
		if !proj.Payable {
			allPayable = false
			break
		}
	}

	// Calculate totals first
	var totalOriginal, totalCurrent, totalPayment, totalInterest float64
	for i, debt := range debts {
		totalOriginal += debt.OriginalBalance
		totalCurrent += debt.CurrentBalance
		totalPayment += debt.MinimumPayment
		totalInterest += projections[i].TotalInterest
	}

	// Build header with DEBT FREE DATE and Total Debt
	var header strings.Builder
	if allPayable {
		header.WriteString(HeaderStyle.Render(fmt.Sprintf("DEBT FREE DATE: %s", FormatDate(debtFreeDate))))
	} else {
		header.WriteString(HeaderStyle.Render("DEBT FREE DATE: ∞ (Some debts are unpayable with current payments)"))
	}
	header.WriteString("\n")

	// Add Total Debt in center
	totalDebtLine := fmt.Sprintf("Total Debt: %s", FormatCurrency(totalCurrent))
	centeredStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("14")).Align(lipgloss.Center).Width(80)
	header.WriteString(centeredStyle.Render(totalDebtLine))
	header.WriteString("\n\n")

	// Create table with new columns
	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("8"))).
		Headers("#", "Creditor", "Original", "Current", "Rate", "Payment", "Interest", "Payoff", "Months", "Years").
		StyleFunc(func(row, col int) lipgloss.Style {
			style := lipgloss.NewStyle()
			// Right-align numeric columns (all except #=0 and Creditor=1)
			if col >= 2 {
				style = style.Align(lipgloss.Right)
			}
			return style
		})

	// Add data rows
	for i, debt := range debts {
		proj := projections[i]

		payoffDateStr := FormatDate(proj.PayoffDate)
		if !proj.Payable {
			payoffDateStr = "Never"
		}

		monthsStr := FormatMonths(proj.MonthsToPayoff, proj.Payable)
		yearsStr := "∞"
		if proj.Payable {
			years := float64(proj.MonthsToPayoff) / 12.0
			yearsStr = fmt.Sprintf("%.2f", years)
		}

		t.Row(
			fmt.Sprintf("%d", i+1), // Order number
			debt.Creditor,
			FormatCurrency(debt.OriginalBalance),
			FormatCurrency(debt.CurrentBalance),
			FormatPercent(debt.APR),
			FormatCurrency(debt.MinimumPayment),
			FormatCurrency(proj.TotalInterest),
			payoffDateStr,
			monthsStr,
			yearsStr,
		)
	}

	// Calculate max months for totals row
	maxMonths := 0
	allDebtsFreePayable := true
	for _, proj := range projections {
		if !proj.Payable {
			allDebtsFreePayable = false
			break
		}
		if proj.MonthsToPayoff > maxMonths {
			maxMonths = proj.MonthsToPayoff
		}
	}

	totalMonthsStr := "∞"
	totalYearsStr := "∞"
	if allDebtsFreePayable {
		totalMonthsStr = fmt.Sprintf("%d", maxMonths)
		totalYearsStr = fmt.Sprintf("%.2f", float64(maxMonths)/12.0)
	}

	// Add separator row (empty row with dashes)
	t.Row("─", "─────────", "────────", "────────", "──────", "────────", "────────", "────────", "──────", "──────")

	// Add total row
	t.Row(
		"",
		"TOTAL",
		FormatCurrency(totalOriginal),
		FormatCurrency(totalCurrent),
		"",
		FormatCurrency(totalPayment),
		FormatCurrency(totalInterest),
		"",
		totalMonthsStr,
		totalYearsStr,
	)

	// Style the table
	styled := t.Render()

	// Build footer with mode, payments, and snowball info
	totalMonthlyPayment := totalPayment + settings.SnowballAmount
	var footer strings.Builder
	footer.WriteString("\n")
	footer.WriteString(InfoStyle.Render(fmt.Sprintf("Mode: %s | Monthly Payment: %s | Snowball Amount: %s | Total Payment: %s",
		strings.ToUpper(string(settings.SortMode)),
		FormatCurrency(totalPayment),
		FormatCurrency(settings.SnowballAmount),
		FormatCurrency(totalMonthlyPayment))))

	return output.String() + header.String() + styled + footer.String()
}
