package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tryonlinux/dave/internal/models"
)

var adjustOrderCmd = &cobra.Command{
	Use:   "adjust-order <creditor|#> <order>",
	Short: "Adjust the order of a debt (manual mode only)",
	Long:  `Change the priority order of a debt. Only works when in manual sort mode.`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		db := GetDB()

		// Check if in manual mode
		settings, err := models.GetSettings(db)
		if err != nil {
			fmt.Printf("Error getting settings: %v\n", err)
			return
		}

		if settings.SortMode != models.SortModeManual {
			fmt.Println("Error: adjust-order only works in manual sort mode")
			fmt.Println("Switch to manual mode with: dave mode manual")
			return
		}

		// Trim whitespace from identifier
		identifier := strings.TrimSpace(args[0])
		if identifier == "" {
			fmt.Println("Error: Debt identifier cannot be empty")
			return
		}

		order, err := strconv.Atoi(args[1])
		if err != nil || order < 1 {
			fmt.Println("Error: Order must be a positive integer")
			return
		}

		// Find debt by index or name
		debt, err := models.GetDebtByIndexOrName(db, identifier, settings.SortMode)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		err = models.UpdateDebtOrder(db, debt.Creditor, order)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		fmt.Printf("Updated %s order to %d\n", debt.Creditor, order)

		// Show updated table
		showCmd.Run(cmd, []string{})
	},
}
