package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tryonlinux/dave/internal/config"
	"github.com/tryonlinux/dave/internal/database"
)

var db *database.DB

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "dave",
	Short: "Dave - Debt tracking and payoff calculator",
	Long: `Dave helps you track your debts and visualize your path to becoming debt-free
using the snowball or avalanche method.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Default behavior: run show command
		showCmd.Run(cmd, args)
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		// Clean up database connection on exit
		cleanupDatabase()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initDatabase)

	// Add all subcommands
	rootCmd.AddCommand(showCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(removeCmd)
	rootCmd.AddCommand(payCmd)
	rootCmd.AddCommand(adjustRateCmd)
	rootCmd.AddCommand(adjustAmountCmd)
	rootCmd.AddCommand(adjustOrderCmd)
	rootCmd.AddCommand(snowballCmd)
	rootCmd.AddCommand(modeCmd)
	rootCmd.AddCommand(resetCmd)
}

// initDatabase initializes the database connection
func initDatabase() {
	dbPath, err := config.GetDatabasePath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting database path: %v\n", err)
		os.Exit(1)
	}

	db, err = database.Open(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening database: %v\n", err)
		os.Exit(1)
	}
}

// GetDB returns the database connection (used by commands)
func GetDB() *database.DB {
	return db
}

// cleanupDatabase closes the database connection
func cleanupDatabase() {
	if db != nil {
		if err := db.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Error closing database: %v\n", err)
		}
	}
}
