package models

import (
	"time"

	"github.com/tryonlinux/dave/internal/database"
)

// Payment represents a payment transaction
type Payment struct {
	ID               int
	DebtID           int
	Amount           float64
	PaymentDate      time.Time
	BalanceBefore    float64
	BalanceAfter     float64
	InterestPortion  float64
	PrincipalPortion float64
	Notes            string
}

// RecordPayment inserts a payment record into the database with current timestamp
func RecordPayment(db *database.DB, debtID int, amount, balanceBefore, balanceAfter, interestPortion float64, notes string) error {
	return RecordPaymentWithDate(db, debtID, amount, balanceBefore, balanceAfter, interestPortion, notes, time.Now())
}

// RecordPaymentWithDate inserts a payment record into the database with a specific date
func RecordPaymentWithDate(db *database.DB, debtID int, amount, balanceBefore, balanceAfter, interestPortion float64, notes string, paymentDate time.Time) error {
	principalPortion := amount - interestPortion

	_, err := db.Exec(`
		INSERT INTO payments (debt_id, amount, payment_date, balance_before, balance_after, interest_portion, principal_portion, notes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		debtID, amount, paymentDate, balanceBefore, balanceAfter, interestPortion, principalPortion, notes)

	return err
}

// GetPaymentsByDebt retrieves all payments for a specific debt
func GetPaymentsByDebt(db *database.DB, debtID int) ([]Payment, error) {
	rows, err := db.Query(`
		SELECT id, debt_id, amount, payment_date, balance_before, balance_after, interest_portion, principal_portion, COALESCE(notes, '')
		FROM payments
		WHERE debt_id = ?
		ORDER BY payment_date DESC`,
		debtID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []Payment
	for rows.Next() {
		var p Payment
		err := rows.Scan(&p.ID, &p.DebtID, &p.Amount, &p.PaymentDate, &p.BalanceBefore, &p.BalanceAfter, &p.InterestPortion, &p.PrincipalPortion, &p.Notes)
		if err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}

	return payments, rows.Err()
}
