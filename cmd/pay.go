package cmd

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/tryonlinux/dave/internal/calculator"
	"github.com/tryonlinux/dave/internal/models"
)

var payCmd = &cobra.Command{
	Use:   "pay <creditor> <amount> [yyyy-mm-dd]",
	Short: "Record a payment on a debt",
	Long:  `Record a payment on a debt. Optionally specify the payment date (defaults to today). This will update the balance and track interest vs principal.`,
	Args:  cobra.RangeArgs(2, 3),
	Run: func(cmd *cobra.Command, args []string) {
		db := GetDB()

		// Trim whitespace from identifier
		identifier := strings.TrimSpace(args[0])
		if identifier == "" {
			fmt.Println("Error: Debt identifier cannot be empty")
			return
		}

		amount, err := strconv.ParseFloat(args[1], 64)
		if err != nil || amount <= 0 {
			fmt.Println("Error: Amount must be a positive number")
			return
		}

		// Parse optional payment date
		var paymentDate time.Time
		if len(args) == 3 {
			paymentDate, err = time.Parse("2006-01-02", args[2])
			if err != nil {
				fmt.Printf("Error: Invalid date format. Use yyyy-mm-dd (e.g., 2024-12-20)\n")
				return
			}
		} else {
			paymentDate = time.Now()
		}

		// Get current sort mode
		settings, err := models.GetSettings(db)
		if err != nil {
			fmt.Printf("Error getting settings: %v\n", err)
			return
		}

		// Find debt by index or name
		debt, err := models.GetDebtByIndexOrName(db, identifier, settings.SortMode)
		if err != nil {
			fmt.Printf("Error: Debt '%s' not found\n", identifier)
			return
		}

		if amount > debt.CurrentBalance {
			fmt.Printf("Error: Payment amount ($%.2f) exceeds current balance ($%.2f)\n", amount, debt.CurrentBalance)
			return
		}

		// Calculate interest portion
		interestPortion := calculator.CalculateInterestPortion(debt.CurrentBalance, debt.APR)
		if interestPortion > amount {
			interestPortion = amount // Payment only covers interest
		}

		balanceBefore := debt.CurrentBalance
		balanceAfter := debt.CurrentBalance - amount

		// Record payment with date
		err = models.RecordPaymentWithDate(db, debt.ID, amount, balanceBefore, balanceAfter, interestPortion, "Regular payment", paymentDate)
		if err != nil {
			fmt.Printf("Error recording payment: %v\n", err)
			return
		}

		// Update debt balance
		err = models.UpdateDebtBalance(db, debt.ID, balanceAfter)
		if err != nil {
			fmt.Printf("Error updating balance: %v\n", err)
			return
		}

		// If debt is paid off, add its minimum payment to the snowball amount
		if balanceAfter <= 0 {
			newSnowball := settings.SnowballAmount + debt.MinimumPayment
			err = models.SetSnowballAmount(db, newSnowball)
			if err == nil {
				fmt.Printf("Payment of $%.2f applied to %s. Debt paid off!\n", amount, debt.Creditor)
				fmt.Printf("Snowball amount increased to $%.2f (added $%.2f from paid-off debt)\n", newSnowball, debt.MinimumPayment)
			} else {
				fmt.Printf("Payment of $%.2f applied to %s. Debt paid off!\n", amount, debt.Creditor)
				fmt.Printf("Warning: Error updating snowball amount: %v\n", err)
			}
		} else {
			fmt.Printf("Payment of $%.2f applied to %s. New balance: $%.2f\n", amount, debt.Creditor, balanceAfter)
		}

		// Show updated table
		showCmd.Run(cmd, []string{})
	},
}
