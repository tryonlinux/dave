package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tryonlinux/dave/internal/models"
)

var addCmd = &cobra.Command{
	Use:   "add <creditor> <balance> <rate> <payment>",
	Short: "Add a new debt",
	Long:  `Add a new debt with creditor name, balance, APR, and minimum monthly payment.`,
	Args:  cobra.ExactArgs(4),
	Run: func(cmd *cobra.Command, args []string) {
		db := GetDB()

		// Trim whitespace from creditor name
		creditor := strings.TrimSpace(args[0])
		if creditor == "" {
			fmt.Println("Error: Creditor name cannot be empty")
			return
		}

		balance, err := strconv.ParseFloat(args[1], 64)
		if err != nil || balance <= 0 {
			fmt.Println("Error: Balance must be a positive number")
			return
		}

		apr, err := strconv.ParseFloat(args[2], 64)
		if err != nil || apr < 0 {
			fmt.Println("Error: APR must be a non-negative number")
			return
		}

		payment, err := strconv.ParseFloat(args[3], 64)
		if err != nil || payment <= 0 {
			fmt.Println("Error: Payment must be a positive number")
			return
		}

		// Get current sort mode
		settings, err := models.GetSettings(db)
		if err != nil {
			fmt.Printf("Error getting settings: %v\n", err)
			return
		}

		// Add debt
		err = models.AddDebt(db, creditor, balance, apr, payment, settings.SortMode)
		if err != nil {
			fmt.Printf("Error adding debt: %v\n", err)
			return
		}

		fmt.Printf("Added %s - $%.2f at %.2f%%\n", creditor, balance, apr)

		// Show updated table
		showCmd.Run(cmd, []string{})
	},
}
