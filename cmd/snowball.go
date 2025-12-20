package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/tryonlinux/dave/internal/models"
)

var snowballCmd = &cobra.Command{
	Use:   "snowball <amount>",
	Short: "Set the extra monthly payment amount",
	Long:  `Set the additional amount to pay toward debts each month (on top of minimum payments).`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		db := GetDB()

		amount, err := strconv.ParseFloat(args[0], 64)
		if err != nil || amount < 0 {
			fmt.Println("Error: Amount must be a non-negative number")
			return
		}

		err = models.SetSnowballAmount(db, amount)
		if err != nil {
			fmt.Printf("Error setting snowball amount: %v\n", err)
			return
		}

		fmt.Printf("Snowball amount set to $%.2f\n", amount)

		// Show updated table
		showCmd.Run(cmd, []string{})
	},
}
