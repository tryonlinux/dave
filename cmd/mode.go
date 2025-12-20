package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tryonlinux/dave/internal/models"
)

var modeCmd = &cobra.Command{
	Use:   "mode <snowball|avalanche|manual>",
	Short: "Change the debt sorting mode",
	Long: `Change how debts are prioritized:
  - snowball: Pay off smallest balance first
  - avalanche: Pay off highest interest rate first
  - manual: Use custom ordering`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		db := GetDB()

		modeStr := args[0]
		var mode models.SortMode

		switch modeStr {
		case "snowball":
			mode = models.SortModeSnowball
		case "avalanche":
			mode = models.SortModeAvalanche
		case "manual":
			mode = models.SortModeManual
		default:
			fmt.Println("Error: Mode must be 'snowball', 'avalanche', or 'manual'")
			return
		}

		// Get current mode
		settings, err := models.GetSettings(db)
		if err != nil {
			fmt.Printf("Error getting settings: %v\n", err)
			return
		}

		// If switching to manual mode, set sequential ordering
		if mode == models.SortModeManual && settings.SortMode != models.SortModeManual {
			err = models.SetManualOrdering(db, settings.SortMode)
			if err != nil {
				fmt.Printf("Error setting manual ordering: %v\n", err)
				return
			}
		}

		// If switching from manual mode, clear ordering
		if mode != models.SortModeManual && settings.SortMode == models.SortModeManual {
			err = models.ClearManualOrdering(db)
			if err != nil {
				fmt.Printf("Error clearing manual ordering: %v\n", err)
				return
			}
		}

		// Update mode
		err = models.SetSortMode(db, mode)
		if err != nil {
			fmt.Printf("Error setting mode: %v\n", err)
			return
		}

		fmt.Printf("Mode set to %s\n", modeStr)

		// Show updated table
		showCmd.Run(cmd, []string{})
	},
}
