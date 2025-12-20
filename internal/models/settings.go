package models

import (
	"strconv"

	"github.com/tryonlinux/dave/internal/database"
)

// Settings represents application settings
type Settings struct {
	SortMode       SortMode
	SnowballAmount float64
}

// GetSettings retrieves current application settings
func GetSettings(db *database.DB) (*Settings, error) {
	var sortMode, snowballAmountStr string

	err := db.QueryRow("SELECT value FROM settings WHERE key = 'sort_mode'").Scan(&sortMode)
	if err != nil {
		return nil, err
	}

	err = db.QueryRow("SELECT value FROM settings WHERE key = 'snowball_amount'").Scan(&snowballAmountStr)
	if err != nil {
		return nil, err
	}

	snowballAmount, err := strconv.ParseFloat(snowballAmountStr, 64)
	if err != nil {
		return nil, err
	}

	return &Settings{
		SortMode:       SortMode(sortMode),
		SnowballAmount: snowballAmount,
	}, nil
}

// SetSortMode updates the sort mode setting
func SetSortMode(db *database.DB, mode SortMode) error {
	_, err := db.Exec("UPDATE settings SET value = ?, updated_at = CURRENT_TIMESTAMP WHERE key = 'sort_mode'", string(mode))
	return err
}

// SetSnowballAmount updates the snowball amount setting
func SetSnowballAmount(db *database.DB, amount float64) error {
	_, err := db.Exec("UPDATE settings SET value = ?, updated_at = CURRENT_TIMESTAMP WHERE key = 'snowball_amount'", strconv.FormatFloat(amount, 'f', 2, 64))
	return err
}
