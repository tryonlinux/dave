package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tryonlinux/dave/internal/models"
)

var adjustRateCmd = &cobra.Command{
	Use:   "adjust-rate <creditor|#> <rate>",
	Short: "Adjust the interest rate for a debt",
	Long:  `Update the APR (Annual Percentage Rate) for a debt.`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		db := GetDB()

		// Trim whitespace from identifier
		identifier := strings.TrimSpace(args[0])
		if identifier == "" {
			fmt.Println("Error: Debt identifier cannot be empty")
			return
		}

		rate, err := strconv.ParseFloat(args[1], 64)
		if err != nil || rate < 0 {
			fmt.Println("Error: Rate must be a non-negative number")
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

		err = models.UpdateDebtAPR(db, debt.Creditor, rate)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		fmt.Printf("Updated %s rate to %.2f%%\n", debt.Creditor, rate)

		// Show updated table
		showCmd.Run(cmd, []string{})
	},
}
