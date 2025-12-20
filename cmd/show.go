package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tryonlinux/dave/internal/calculator"
	"github.com/tryonlinux/dave/internal/display"
	"github.com/tryonlinux/dave/internal/models"
)

var showCmd = &cobra.Command{
	Use:   "show",
	Short: "Display debt table with payoff projections",
	Long:  `Shows all debts with their current balances, projected payoff dates, and the overall debt-free date.`,
	Run: func(cmd *cobra.Command, args []string) {
		db := GetDB()

		// Get settings
		settings, err := models.GetSettings(db)
		if err != nil {
			fmt.Printf("Error getting settings: %v\n", err)
			return
		}

		// Get debts sorted by current mode
		debts, err := models.GetAllDebts(db, settings.SortMode)
		if err != nil {
			fmt.Printf("Error retrieving debts: %v\n", err)
			return
		}

		// Calculate projections
		projections := calculator.ProjectPayoffTimeline(debts, settings.SnowballAmount)

		// Render table
		output := display.RenderDebtsTable(debts, projections, settings)
		fmt.Println(output)
	},
}
