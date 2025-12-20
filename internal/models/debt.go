package models

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/tryonlinux/dave/internal/database"
)

// Debt represents a debt entry
type Debt struct {
	ID              int
	Creditor        string
	OriginalBalance float64
	CurrentBalance  float64
	APR             float64
	MinimumPayment  float64
	CustomOrder     sql.NullInt64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// SortMode defines the sorting strategy for debts
type SortMode string

const (
	SortModeSnowball  SortMode = "snowball"
	SortModeAvalanche SortMode = "avalanche"
	SortModeManual    SortMode = "manual"
)

// AddDebt inserts a new debt into the database
func AddDebt(db *database.DB, creditor string, balance, apr, payment float64, mode SortMode) error {
	var customOrder sql.NullInt64

	// If manual mode, assign next custom_order
	if mode == SortModeManual {
		var maxOrder int
		err := db.QueryRow("SELECT COALESCE(MAX(custom_order), 0) FROM debts").Scan(&maxOrder)
		if err != nil {
			return err
		}
		customOrder = sql.NullInt64{Int64: int64(maxOrder + 1), Valid: true}
	}

	_, err := db.Exec(`
		INSERT INTO debts (creditor, original_balance, current_balance, apr, minimum_payment, custom_order)
		VALUES (?, ?, ?, ?, ?, ?)`,
		creditor, balance, balance, apr, payment, customOrder)

	return err
}

// GetAllDebts retrieves all active debts (with balance > 0) sorted by the given mode
func GetAllDebts(db *database.DB, mode SortMode) ([]Debt, error) {
	var query string

	// Use explicit query selection instead of string concatenation to prevent SQL injection
	switch mode {
	case SortModeSnowball:
		query = "SELECT id, creditor, original_balance, current_balance, apr, minimum_payment, custom_order, created_at, updated_at FROM debts WHERE current_balance > 0 ORDER BY current_balance ASC"
	case SortModeAvalanche:
		query = "SELECT id, creditor, original_balance, current_balance, apr, minimum_payment, custom_order, created_at, updated_at FROM debts WHERE current_balance > 0 ORDER BY apr DESC"
	case SortModeManual:
		query = "SELECT id, creditor, original_balance, current_balance, apr, minimum_payment, custom_order, created_at, updated_at FROM debts WHERE current_balance > 0 ORDER BY custom_order ASC"
	default:
		query = "SELECT id, creditor, original_balance, current_balance, apr, minimum_payment, custom_order, created_at, updated_at FROM debts WHERE current_balance > 0 ORDER BY current_balance ASC"
	}

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var debts []Debt
	for rows.Next() {
		var d Debt
		err := rows.Scan(&d.ID, &d.Creditor, &d.OriginalBalance, &d.CurrentBalance, &d.APR, &d.MinimumPayment, &d.CustomOrder, &d.CreatedAt, &d.UpdatedAt)
		if err != nil {
			return nil, err
		}
		debts = append(debts, d)
	}

	return debts, rows.Err()
}

// GetDebtByCreditor finds a debt by creditor name (case-insensitive)
func GetDebtByCreditor(db *database.DB, creditor string) (*Debt, error) {
	var d Debt
	err := db.QueryRow(`
		SELECT id, creditor, original_balance, current_balance, apr, minimum_payment, custom_order, created_at, updated_at
		FROM debts
		WHERE LOWER(creditor) = LOWER(?)`,
		creditor).Scan(&d.ID, &d.Creditor, &d.OriginalBalance, &d.CurrentBalance, &d.APR, &d.MinimumPayment, &d.CustomOrder, &d.CreatedAt, &d.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &d, nil
}

// GetDebtByIndexOrName finds a debt by position (1-based index) or creditor name
// If identifier is a number, it finds the debt at that position in the sorted list
// Otherwise, it finds the debt by creditor name
func GetDebtByIndexOrName(db *database.DB, identifier string, mode SortMode) (*Debt, error) {
	// Try to parse as integer (1-based index)
	var index int
	_, err := fmt.Sscanf(identifier, "%d", &index)

	if err == nil && index > 0 {
		// It's a number - get debt by position
		debts, err := GetAllDebts(db, mode)
		if err != nil {
			return nil, err
		}

		if index > len(debts) {
			return nil, fmt.Errorf("debt position %d not found (only %d debts)", index, len(debts))
		}

		return &debts[index-1], nil
	}

	// Not a number - get by creditor name
	return GetDebtByCreditor(db, identifier)
}

// UpdateDebtBalance updates the current balance of a debt
func UpdateDebtBalance(db *database.DB, debtID int, newBalance float64) error {
	_, err := db.Exec("UPDATE debts SET current_balance = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", newBalance, debtID)
	return err
}

// UpdateDebtAPR updates the APR of a debt
func UpdateDebtAPR(db *database.DB, creditor string, newAPR float64) error {
	_, err := db.Exec("UPDATE debts SET apr = ?, updated_at = CURRENT_TIMESTAMP WHERE LOWER(creditor) = LOWER(?)", newAPR, creditor)
	return err
}

// UpdateDebtAmount updates the current balance of a debt by creditor name
func UpdateDebtAmount(db *database.DB, creditor string, newAmount float64) error {
	_, err := db.Exec("UPDATE debts SET current_balance = ?, updated_at = CURRENT_TIMESTAMP WHERE LOWER(creditor) = LOWER(?)", newAmount, creditor)
	return err
}

// UpdateDebtOrder updates the custom order of a debt (manual mode only)
func UpdateDebtOrder(db *database.DB, creditor string, order int) error {
	_, err := db.Exec("UPDATE debts SET custom_order = ?, updated_at = CURRENT_TIMESTAMP WHERE LOWER(creditor) = LOWER(?)", order, creditor)
	return err
}

// RemoveDebt deletes a debt by creditor name
func RemoveDebt(db *database.DB, creditor string) error {
	result, err := db.Exec("DELETE FROM debts WHERE LOWER(creditor) = LOWER(?)", creditor)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("debt '%s' not found", creditor)
	}

	return nil
}

// SetManualOrdering assigns sequential custom_order to all debts in current sorted order
func SetManualOrdering(db *database.DB, currentMode SortMode) error {
	debts, err := GetAllDebts(db, currentMode)
	if err != nil {
		return err
	}

	for i, debt := range debts {
		_, err := db.Exec("UPDATE debts SET custom_order = ? WHERE id = ?", i+1, debt.ID)
		if err != nil {
			return err
		}
	}

	return nil
}

// ClearManualOrdering sets all custom_order values to NULL
func ClearManualOrdering(db *database.DB) error {
	_, err := db.Exec("UPDATE debts SET custom_order = NULL")
	return err
}
