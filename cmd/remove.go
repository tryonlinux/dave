package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tryonlinux/dave/internal/models"
)

var removeCmd = &cobra.Command{
	Use:   "remove <creditor|#>",
	Short: "Remove a debt",
	Long:  `Remove a debt by creditor name or position number. This will also delete all payment history for this debt.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		db := GetDB()

		// Trim whitespace from identifier
		identifier := strings.TrimSpace(args[0])
		if identifier == "" {
			fmt.Println("Error: Debt identifier cannot be empty")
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

		// Remove by creditor name
		err = models.RemoveDebt(db, debt.Creditor)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		fmt.Printf("Removed %s\n", debt.Creditor)

		// Show updated table
		showCmd.Run(cmd, []string{})
	},
}
