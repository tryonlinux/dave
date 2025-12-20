package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tryonlinux/dave/internal/models"
)

var adjustAmountCmd = &cobra.Command{
	Use:   "adjust-amount <creditor|#> <amount>",
	Short: "Adjust the current balance for a debt",
	Long:  `Manually adjust the current balance for a debt (use for corrections or adjustments).`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		db := GetDB()

		// Trim whitespace from identifier
		identifier := strings.TrimSpace(args[0])
		if identifier == "" {
			fmt.Println("Error: Debt identifier cannot be empty")
			return
		}

		amount, err := strconv.ParseFloat(args[1], 64)
		if err != nil || amount < 0 {
			fmt.Println("Error: Amount must be a non-negative number")
			return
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
			fmt.Printf("Error: %v\n", err)
			return
		}

		err = models.UpdateDebtAmount(db, debt.Creditor, amount)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		fmt.Printf("Updated %s balance to $%.2f\n", debt.Creditor, amount)

		// Show updated table
		showCmd.Run(cmd, []string{})
	},
}
