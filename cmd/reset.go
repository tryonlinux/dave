package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tryonlinux/dave/internal/models"
)

var resetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Clear all debts and start over",
	Long:  `Deletes all debts, payments, and resets settings to defaults. This action cannot be undone. You will be prompted for confirmation.`,
	Run: func(cmd *cobra.Command, args []string) {
		db := GetDB()

		// Get confirmation from user
		fmt.Println("WARNING: This will delete ALL debts, payment history, and reset all settings.")
		fmt.Print("Are you sure you want to continue? (yes/no): ")

		reader := bufio.NewReader(os.Stdin)
		response, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading input: %v\n", err)
			return
		}

		response = strings.TrimSpace(strings.ToLower(response))
		if response != "yes" && response != "y" {
			fmt.Println("Reset cancelled.")
			return
		}

		// Delete all payments first
		_, err = db.Exec("DELETE FROM payments")
		if err != nil {
			fmt.Printf("Error deleting payments: %v\n", err)
			return
		}

		// Delete all debts
		_, err = db.Exec("DELETE FROM debts")
		if err != nil {
			fmt.Printf("Error deleting debts: %v\n", err)
			return
		}

		// Reset settings to defaults
		err = models.SetSortMode(db, models.SortModeSnowball)
		if err != nil {
			fmt.Printf("Error resetting sort mode: %v\n", err)
			return
		}

		err = models.SetSnowballAmount(db, 0.0)
		if err != nil {
			fmt.Printf("Error resetting snowball amount: %v\n", err)
			return
		}

		fmt.Println("All debts and payment history have been deleted.")
		fmt.Println("Settings have been reset to defaults (mode: snowball, snowball amount: $0.00).")
		fmt.Println("You can start fresh by adding new debts with: dave add <creditor> <balance> <rate> <payment>")
	},
}
