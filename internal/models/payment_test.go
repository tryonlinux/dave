package models

import (
	"testing"
	"time"
)

func TestRecordPaymentAndGetPayments(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Add a debt first
	AddDebt(db, "Card A", 1000, 12, 100, SortModeSnowball)
	debt, _ := GetDebtByCreditor(db, "Card A")

	// Test RecordPayment (uses current time)
	err := RecordPayment(db, debt.ID, 100, 1000, 900, 10, "First payment")
	if err != nil {
		t.Fatalf("Failed to record payment: %v", err)
	}

	// Test RecordPaymentWithDate
	pastDate := time.Now().AddDate(0, -1, 0)
	err = RecordPaymentWithDate(db, debt.ID, 100, 1100, 1000, 11, "Past payment", pastDate)
	if err != nil {
		t.Fatalf("Failed to record past payment: %v", err)
	}

	// Get payments
	payments, err := GetPaymentsByDebt(db, debt.ID)
	if err != nil {
		t.Fatalf("Failed to get payments: %v", err)
	}

	if len(payments) != 2 {
		t.Errorf("Expected 2 payments, got %d", len(payments))
	}

	// Should be sorted descending by date, so first is RecordPayment, second is RecordPaymentWithDate
	if payments[0].Notes != "First payment" {
		t.Errorf("Expected first payment to be 'First payment', got '%s'", payments[0].Notes)
	}
	if payments[1].Notes != "Past payment" {
		t.Errorf("Expected second payment to be 'Past payment', got '%s'", payments[1].Notes)
	}

	// Test calculated principal portion
	if payments[0].PrincipalPortion != 90 { // 100 amount - 10 interest
		t.Errorf("Expected principal portion 90, got %v", payments[0].PrincipalPortion)
	}
}

func TestGetPaymentsByDebt_Error(t *testing.T) {
	db := setupTestDB(t)
	db.Close() // Cause an error
	_, err := GetPaymentsByDebt(db, 1)
	if err == nil {
		t.Errorf("Expected error getting payments on closed DB")
	}
}

func TestRecordPayment_Error(t *testing.T) {
	db := setupTestDB(t)
	db.Close()
	err := RecordPayment(db, 1, 100, 1000, 900, 10, "")
	if err == nil {
		t.Errorf("Expected error recording payment on closed DB")
	}
}
