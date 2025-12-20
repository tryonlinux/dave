package tests

import (
	"testing"
	"time"

	"github.com/tryonlinux/dave/internal/database"
	"github.com/tryonlinux/dave/internal/models"
)

// setupTestDB creates an in-memory database for testing
func setupTestDB(t *testing.T) *database.DB {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	return db
}

func TestAddDebt(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	t.Run("Add debt in snowball mode", func(t *testing.T) {
		err := models.AddDebt(db, "Test Card", 1000.0, 15.0, 50.0, models.SortModeSnowball)
		if err != nil {
			t.Errorf("Failed to add debt: %v", err)
		}

		// Verify debt was added
		debt, err := models.GetDebtByCreditor(db, "Test Card")
		if err != nil {
			t.Errorf("Failed to retrieve debt: %v", err)
		}

		if debt.Creditor != "Test Card" {
			t.Errorf("Expected creditor 'Test Card', got '%s'", debt.Creditor)
		}

		if debt.CurrentBalance != 1000.0 {
			t.Errorf("Expected balance 1000.0, got %.2f", debt.CurrentBalance)
		}

		if debt.OriginalBalance != 1000.0 {
			t.Errorf("Expected original balance 1000.0, got %.2f", debt.OriginalBalance)
		}

		// In snowball/avalanche mode, custom_order should be NULL
		if debt.CustomOrder.Valid {
			t.Error("Custom order should be NULL in snowball mode")
		}
	})

	t.Run("Add debt in manual mode", func(t *testing.T) {
		err := models.AddDebt(db, "Manual Card", 2000.0, 12.0, 75.0, models.SortModeManual)
		if err != nil {
			t.Errorf("Failed to add debt: %v", err)
		}

		debt, err := models.GetDebtByCreditor(db, "Manual Card")
		if err != nil {
			t.Errorf("Failed to retrieve debt: %v", err)
		}

		// In manual mode, custom_order should be set
		if !debt.CustomOrder.Valid {
			t.Error("Custom order should be set in manual mode")
		}

		if debt.CustomOrder.Int64 < 1 { // Should have a valid order
			t.Errorf("Expected custom order >= 1, got %d", debt.CustomOrder.Int64)
		}
	})

	t.Run("Duplicate creditor name", func(t *testing.T) {
		err := models.AddDebt(db, "Test Card", 500.0, 10.0, 25.0, models.SortModeSnowball)
		if err == nil {
			t.Error("Expected error when adding duplicate creditor, got nil")
		}
	})
}

func TestGetAllDebts_Sorting(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Add debts with different balances and rates
	models.AddDebt(db, "High Balance", 10000.0, 5.0, 200.0, models.SortModeSnowball)
	models.AddDebt(db, "Low Balance", 1000.0, 15.0, 50.0, models.SortModeSnowball)
	models.AddDebt(db, "Medium Balance", 5000.0, 20.0, 100.0, models.SortModeSnowball)

	t.Run("Snowball mode sorting (lowest balance first)", func(t *testing.T) {
		debts, err := models.GetAllDebts(db, models.SortModeSnowball)
		if err != nil {
			t.Fatalf("Failed to get debts: %v", err)
		}

		if len(debts) != 3 {
			t.Fatalf("Expected 3 debts, got %d", len(debts))
		}

		// Should be sorted by balance ascending
		if debts[0].Creditor != "Low Balance" {
			t.Errorf("First debt should be 'Low Balance', got '%s'", debts[0].Creditor)
		}

		if debts[1].Creditor != "Medium Balance" {
			t.Errorf("Second debt should be 'Medium Balance', got '%s'", debts[1].Creditor)
		}

		if debts[2].Creditor != "High Balance" {
			t.Errorf("Third debt should be 'High Balance', got '%s'", debts[2].Creditor)
		}
	})

	t.Run("Avalanche mode sorting (highest rate first)", func(t *testing.T) {
		debts, err := models.GetAllDebts(db, models.SortModeAvalanche)
		if err != nil {
			t.Fatalf("Failed to get debts: %v", err)
		}

		// Should be sorted by APR descending
		if debts[0].Creditor != "Medium Balance" { // 20% APR
			t.Errorf("First debt should be 'Medium Balance' (highest APR), got '%s'", debts[0].Creditor)
		}

		if debts[1].Creditor != "Low Balance" { // 15% APR
			t.Errorf("Second debt should be 'Low Balance', got '%s'", debts[1].Creditor)
		}

		if debts[2].Creditor != "High Balance" { // 5% APR
			t.Errorf("Third debt should be 'High Balance' (lowest APR), got '%s'", debts[2].Creditor)
		}
	})
}

func TestUpdateDebtBalance(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	models.AddDebt(db, "Test Card", 1000.0, 15.0, 50.0, models.SortModeSnowball)

	debt, _ := models.GetDebtByCreditor(db, "Test Card")

	err := models.UpdateDebtBalance(db, debt.ID, 750.0)
	if err != nil {
		t.Errorf("Failed to update balance: %v", err)
	}

	updated, err := models.GetDebtByCreditor(db, "Test Card")
	if err != nil {
		t.Errorf("Failed to retrieve updated debt: %v", err)
	}

	if updated.CurrentBalance != 750.0 {
		t.Errorf("Expected balance 750.0, got %.2f", updated.CurrentBalance)
	}

	// Original balance should remain unchanged
	if updated.OriginalBalance != 1000.0 {
		t.Errorf("Original balance should remain 1000.0, got %.2f", updated.OriginalBalance)
	}
}

func TestRemoveDebt(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	models.AddDebt(db, "To Remove", 1000.0, 15.0, 50.0, models.SortModeSnowball)

	err := models.RemoveDebt(db, "To Remove")
	if err != nil {
		t.Errorf("Failed to remove debt: %v", err)
	}

	// Should not be able to retrieve removed debt
	_, err = models.GetDebtByCreditor(db, "To Remove")
	if err == nil {
		t.Error("Expected error when retrieving removed debt, got nil")
	}
}

func TestRemoveDebt_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	err := models.RemoveDebt(db, "Nonexistent")
	if err == nil {
		t.Error("Expected error when removing nonexistent debt, got nil")
	}
}

func TestUpdateDebtAPR(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	models.AddDebt(db, "Rate Test", 1000.0, 15.0, 50.0, models.SortModeSnowball)

	err := models.UpdateDebtAPR(db, "Rate Test", 12.5)
	if err != nil {
		t.Errorf("Failed to update APR: %v", err)
	}

	debt, _ := models.GetDebtByCreditor(db, "Rate Test")

	if debt.APR != 12.5 {
		t.Errorf("Expected APR 12.5, got %.2f", debt.APR)
	}
}

func TestSetManualOrdering(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Add debts in snowball mode
	models.AddDebt(db, "First", 3000.0, 15.0, 100.0, models.SortModeSnowball)
	models.AddDebt(db, "Second", 1000.0, 12.0, 50.0, models.SortModeSnowball)
	models.AddDebt(db, "Third", 2000.0, 18.0, 75.0, models.SortModeSnowball)

	// In snowball mode, they're sorted by balance: Second, Third, First
	err := models.SetManualOrdering(db, models.SortModeSnowball)
	if err != nil {
		t.Errorf("Failed to set manual ordering: %v", err)
	}

	// Verify custom_order was set for all debts
	debts, _ := models.GetAllDebts(db, models.SortModeManual)

	for i, debt := range debts {
		if !debt.CustomOrder.Valid {
			t.Errorf("Debt %s should have custom_order set", debt.Creditor)
		}

		expectedOrder := int64(i + 1)
		if debt.CustomOrder.Int64 != expectedOrder {
			t.Errorf("Debt %s: expected order %d, got %d", debt.Creditor, expectedOrder, debt.CustomOrder.Int64)
		}
	}
}

func TestClearManualOrdering(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Add debts in manual mode
	models.AddDebt(db, "First", 1000.0, 15.0, 50.0, models.SortModeManual)
	models.AddDebt(db, "Second", 2000.0, 12.0, 75.0, models.SortModeManual)

	// Clear ordering
	err := models.ClearManualOrdering(db)
	if err != nil {
		t.Errorf("Failed to clear manual ordering: %v", err)
	}

	// Verify custom_order is NULL for all debts
	debts, _ := models.GetAllDebts(db, models.SortModeSnowball)

	for _, debt := range debts {
		if debt.CustomOrder.Valid {
			t.Errorf("Debt %s should have NULL custom_order after clearing", debt.Creditor)
		}
	}
}

func TestSettings(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	t.Run("Get default settings", func(t *testing.T) {
		settings, err := models.GetSettings(db)
		if err != nil {
			t.Fatalf("Failed to get settings: %v", err)
		}

		if settings.SortMode != models.SortModeSnowball {
			t.Errorf("Default sort mode should be snowball, got %s", settings.SortMode)
		}

		if settings.SnowballAmount != 0.0 {
			t.Errorf("Default snowball amount should be 0, got %.2f", settings.SnowballAmount)
		}
	})

	t.Run("Set sort mode", func(t *testing.T) {
		err := models.SetSortMode(db, models.SortModeAvalanche)
		if err != nil {
			t.Errorf("Failed to set sort mode: %v", err)
		}

		settings, _ := models.GetSettings(db)

		if settings.SortMode != models.SortModeAvalanche {
			t.Errorf("Expected avalanche mode, got %s", settings.SortMode)
		}
	})

	t.Run("Set snowball amount", func(t *testing.T) {
		err := models.SetSnowballAmount(db, 500.0)
		if err != nil {
			t.Errorf("Failed to set snowball amount: %v", err)
		}

		settings, _ := models.GetSettings(db)

		if settings.SnowballAmount != 500.0 {
			t.Errorf("Expected snowball amount 500.0, got %.2f", settings.SnowballAmount)
		}
	})
}

func TestRecordPayment(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	models.AddDebt(db, "Payment Test", 1000.0, 15.0, 50.0, models.SortModeSnowball)
	debt, _ := models.GetDebtByCreditor(db, "Payment Test")

	t.Run("Record payment with current date", func(t *testing.T) {
		err := models.RecordPayment(db, debt.ID, 200.0, 1000.0, 800.0, 12.5, "Test payment")
		if err != nil {
			t.Errorf("Failed to record payment: %v", err)
		}

		payments, err := models.GetPaymentsByDebt(db, debt.ID)
		if err != nil {
			t.Errorf("Failed to get payments: %v", err)
		}

		if len(payments) != 1 {
			t.Fatalf("Expected 1 payment, got %d", len(payments))
		}

		payment := payments[0]

		if payment.Amount != 200.0 {
			t.Errorf("Expected amount 200.0, got %.2f", payment.Amount)
		}

		if payment.BalanceBefore != 1000.0 {
			t.Errorf("Expected balance before 1000.0, got %.2f", payment.BalanceBefore)
		}

		if payment.BalanceAfter != 800.0 {
			t.Errorf("Expected balance after 800.0, got %.2f", payment.BalanceAfter)
		}

		if payment.InterestPortion != 12.5 {
			t.Errorf("Expected interest portion 12.5, got %.2f", payment.InterestPortion)
		}

		expectedPrincipal := 200.0 - 12.5
		if payment.PrincipalPortion != expectedPrincipal {
			t.Errorf("Expected principal portion %.2f, got %.2f", expectedPrincipal, payment.PrincipalPortion)
		}
	})

	t.Run("Record payment with specific date", func(t *testing.T) {
		specificDate := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)

		err := models.RecordPaymentWithDate(db, debt.ID, 100.0, 800.0, 700.0, 10.0, "Backdated payment", specificDate)
		if err != nil {
			t.Errorf("Failed to record payment with date: %v", err)
		}

		payments, _ := models.GetPaymentsByDebt(db, debt.ID)

		// Should have 2 payments now
		if len(payments) != 2 {
			t.Fatalf("Expected 2 payments, got %d", len(payments))
		}

		// Payments are ordered by date DESC, so backdated one might be second
		found := false
		for _, p := range payments {
			if p.Amount == 100.0 {
				found = true
				// Check date (allowing for timezone differences)
				if p.PaymentDate.Year() != 2024 || p.PaymentDate.Month() != 6 || p.PaymentDate.Day() != 15 {
					t.Errorf("Expected date 2024-06-15, got %v", p.PaymentDate)
				}
			}
		}

		if !found {
			t.Error("Backdated payment not found")
		}
	})
}

func TestGetDebtByCreditor_CaseInsensitive(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	models.AddDebt(db, "Test Card", 1000.0, 15.0, 50.0, models.SortModeSnowball)

	// Should find with different case
	debt, err := models.GetDebtByCreditor(db, "test card")
	if err != nil {
		t.Errorf("Failed to find debt with lowercase: %v", err)
	}

	if debt.Creditor != "Test Card" {
		t.Errorf("Expected 'Test Card', got '%s'", debt.Creditor)
	}

	// Should find with uppercase
	debt, err = models.GetDebtByCreditor(db, "TEST CARD")
	if err != nil {
		t.Errorf("Failed to find debt with uppercase: %v", err)
	}

	if debt.Creditor != "Test Card" {
		t.Errorf("Expected 'Test Card', got '%s'", debt.Creditor)
	}
}

func TestGetDebtByIndexOrName(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Add debts in snowball mode
	models.AddDebt(db, "Small Debt", 1000.0, 15.0, 50.0, models.SortModeSnowball)
	models.AddDebt(db, "Medium Debt", 5000.0, 12.0, 150.0, models.SortModeSnowball)
	models.AddDebt(db, "Large Debt", 10000.0, 8.0, 300.0, models.SortModeSnowball)

	t.Run("Get by index - snowball mode", func(t *testing.T) {
		// In snowball mode, debts are sorted by balance ascending
		// Position 1 should be Small Debt (1000)
		debt, err := models.GetDebtByIndexOrName(db, "1", models.SortModeSnowball)
		if err != nil {
			t.Fatalf("Failed to get debt by index: %v", err)
		}

		if debt.Creditor != "Small Debt" {
			t.Errorf("Expected 'Small Debt', got '%s'", debt.Creditor)
		}

		// Position 2 should be Medium Debt (5000)
		debt, err = models.GetDebtByIndexOrName(db, "2", models.SortModeSnowball)
		if err != nil {
			t.Fatalf("Failed to get debt by index: %v", err)
		}

		if debt.Creditor != "Medium Debt" {
			t.Errorf("Expected 'Medium Debt', got '%s'", debt.Creditor)
		}

		// Position 3 should be Large Debt (10000)
		debt, err = models.GetDebtByIndexOrName(db, "3", models.SortModeSnowball)
		if err != nil {
			t.Fatalf("Failed to get debt by index: %v", err)
		}

		if debt.Creditor != "Large Debt" {
			t.Errorf("Expected 'Large Debt', got '%s'", debt.Creditor)
		}
	})

	t.Run("Get by index - avalanche mode", func(t *testing.T) {
		// In avalanche mode, debts are sorted by APR descending
		// Position 1 should be Small Debt (15%)
		debt, err := models.GetDebtByIndexOrName(db, "1", models.SortModeAvalanche)
		if err != nil {
			t.Fatalf("Failed to get debt by index: %v", err)
		}

		if debt.Creditor != "Small Debt" {
			t.Errorf("Expected 'Small Debt' (highest APR), got '%s'", debt.Creditor)
		}

		// Position 2 should be Medium Debt (12%)
		debt, err = models.GetDebtByIndexOrName(db, "2", models.SortModeAvalanche)
		if err != nil {
			t.Fatalf("Failed to get debt by index: %v", err)
		}

		if debt.Creditor != "Medium Debt" {
			t.Errorf("Expected 'Medium Debt', got '%s'", debt.Creditor)
		}
	})

	t.Run("Get by name", func(t *testing.T) {
		// Should still work by name
		debt, err := models.GetDebtByIndexOrName(db, "Medium Debt", models.SortModeSnowball)
		if err != nil {
			t.Fatalf("Failed to get debt by name: %v", err)
		}

		if debt.Creditor != "Medium Debt" {
			t.Errorf("Expected 'Medium Debt', got '%s'", debt.Creditor)
		}

		// Should be case-insensitive
		debt, err = models.GetDebtByIndexOrName(db, "LARGE DEBT", models.SortModeSnowball)
		if err != nil {
			t.Fatalf("Failed to get debt by uppercase name: %v", err)
		}

		if debt.Creditor != "Large Debt" {
			t.Errorf("Expected 'Large Debt', got '%s'", debt.Creditor)
		}
	})

	t.Run("Invalid index", func(t *testing.T) {
		// Index 0 should fail
		_, err := models.GetDebtByIndexOrName(db, "0", models.SortModeSnowball)
		if err == nil {
			t.Error("Expected error for index 0, got nil")
		}

		// Index out of range should fail
		_, err = models.GetDebtByIndexOrName(db, "10", models.SortModeSnowball)
		if err == nil {
			t.Error("Expected error for out of range index, got nil")
		}
	})

	t.Run("Nonexistent name", func(t *testing.T) {
		_, err := models.GetDebtByIndexOrName(db, "Nonexistent", models.SortModeSnowball)
		if err == nil {
			t.Error("Expected error for nonexistent debt, got nil")
		}
	})
}

func TestGetAllDebts_HidesPaidDebts(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Add debts
	models.AddDebt(db, "Active Debt", 1000.0, 15.0, 50.0, models.SortModeSnowball)
	models.AddDebt(db, "Paid Debt", 500.0, 12.0, 25.0, models.SortModeSnowball)

	// Pay off one debt
	models.UpdateDebtAmount(db, "Paid Debt", 0.0)

	// Get all debts
	debts, err := models.GetAllDebts(db, models.SortModeSnowball)
	if err != nil {
		t.Fatalf("Failed to get debts: %v", err)
	}

	// Should only return active debts (balance > 0)
	if len(debts) != 1 {
		t.Errorf("Expected 1 active debt, got %d", len(debts))
	}

	if len(debts) > 0 && debts[0].Creditor != "Active Debt" {
		t.Errorf("Expected 'Active Debt', got '%s'", debts[0].Creditor)
	}
}

func TestResetDatabase(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Add some debts
	models.AddDebt(db, "Credit Card", 5000.0, 18.5, 150.0, models.SortModeSnowball)
	models.AddDebt(db, "Car Loan", 15000.0, 5.5, 350.0, models.SortModeSnowball)
	models.AddDebt(db, "Student Loan", 25000.0, 4.2, 200.0, models.SortModeSnowball)

	// Make some payments
	debt1, _ := models.GetDebtByCreditor(db, "Credit Card")
	debt2, _ := models.GetDebtByCreditor(db, "Car Loan")

	models.RecordPayment(db, debt1.ID, 200.0, 5000.0, 4800.0, 77.08, "Payment 1")
	models.RecordPayment(db, debt2.ID, 500.0, 15000.0, 14500.0, 68.75, "Payment 2")

	// Change settings
	models.SetSortMode(db, models.SortModeAvalanche)
	models.SetSnowballAmount(db, 500.0)

	// Verify data exists before reset
	debts, _ := models.GetAllDebts(db, models.SortModeAvalanche)
	if len(debts) != 3 {
		t.Errorf("Expected 3 debts before reset, got %d", len(debts))
	}

	payments1, _ := models.GetPaymentsByDebt(db, debt1.ID)
	if len(payments1) != 1 {
		t.Errorf("Expected 1 payment for debt1 before reset, got %d", len(payments1))
	}

	settings, _ := models.GetSettings(db)
	if settings.SortMode != models.SortModeAvalanche {
		t.Errorf("Expected avalanche mode before reset, got %s", settings.SortMode)
	}

	if settings.SnowballAmount != 500.0 {
		t.Errorf("Expected snowball amount 500.0 before reset, got %.2f", settings.SnowballAmount)
	}

	// Perform reset (same operations as reset command)
	_, err := db.Exec("DELETE FROM payments")
	if err != nil {
		t.Fatalf("Failed to delete payments: %v", err)
	}

	_, err = db.Exec("DELETE FROM debts")
	if err != nil {
		t.Fatalf("Failed to delete debts: %v", err)
	}

	err = models.SetSortMode(db, models.SortModeSnowball)
	if err != nil {
		t.Fatalf("Failed to reset sort mode: %v", err)
	}

	err = models.SetSnowballAmount(db, 0.0)
	if err != nil {
		t.Fatalf("Failed to reset snowball amount: %v", err)
	}

	// Verify everything is cleared
	debtsAfter, _ := models.GetAllDebts(db, models.SortModeSnowball)
	if len(debtsAfter) != 0 {
		t.Errorf("Expected 0 debts after reset, got %d", len(debtsAfter))
	}

	// Verify payments are deleted (checking both debts)
	paymentsAfter1, _ := models.GetPaymentsByDebt(db, debt1.ID)
	if len(paymentsAfter1) != 0 {
		t.Errorf("Expected 0 payments for debt1 after reset, got %d", len(paymentsAfter1))
	}

	paymentsAfter2, _ := models.GetPaymentsByDebt(db, debt2.ID)
	if len(paymentsAfter2) != 0 {
		t.Errorf("Expected 0 payments for debt2 after reset, got %d", len(paymentsAfter2))
	}

	// Verify settings are reset to defaults
	settingsAfter, _ := models.GetSettings(db)
	if settingsAfter.SortMode != models.SortModeSnowball {
		t.Errorf("Expected snowball mode after reset, got %s", settingsAfter.SortMode)
	}

	if settingsAfter.SnowballAmount != 0.0 {
		t.Errorf("Expected snowball amount 0.0 after reset, got %.2f", settingsAfter.SnowballAmount)
	}
}
