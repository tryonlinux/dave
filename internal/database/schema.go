package database

const schema = `
CREATE TABLE IF NOT EXISTS debts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    creditor TEXT NOT NULL UNIQUE,
    original_balance REAL NOT NULL,
    current_balance REAL NOT NULL,
    apr REAL NOT NULL,
    minimum_payment REAL NOT NULL,
    custom_order INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_debts_creditor ON debts(creditor);
CREATE INDEX IF NOT EXISTS idx_debts_custom_order ON debts(custom_order);
CREATE INDEX IF NOT EXISTS idx_debts_current_balance ON debts(current_balance);
CREATE INDEX IF NOT EXISTS idx_debts_apr ON debts(apr);

CREATE TABLE IF NOT EXISTS payments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    debt_id INTEGER NOT NULL,
    amount REAL NOT NULL,
    payment_date DATETIME DEFAULT CURRENT_TIMESTAMP,
    balance_before REAL NOT NULL,
    balance_after REAL NOT NULL,
    interest_portion REAL DEFAULT 0,
    principal_portion REAL,
    notes TEXT,
    FOREIGN KEY (debt_id) REFERENCES debts(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_payments_debt_id ON payments(debt_id);
CREATE INDEX IF NOT EXISTS idx_payments_date ON payments(payment_date);

CREATE TABLE IF NOT EXISTS settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`

const defaultSettings = `
INSERT OR IGNORE INTO settings (key, value) VALUES ('sort_mode', 'snowball');
INSERT OR IGNORE INTO settings (key, value) VALUES ('snowball_amount', '0.00');
`

// InitializeSchema creates all tables and inserts default settings
func InitializeSchema(db *DB) error {
	if _, err := db.Exec(schema); err != nil {
		return err
	}

	if _, err := db.Exec(defaultSettings); err != nil {
		return err
	}

	return nil
}
