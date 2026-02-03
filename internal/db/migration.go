package db

import (
	"database/sql"
	"fmt"
	"log"
)

const migrationSchema = `
-- Create merchants table
CREATE TABLE IF NOT EXISTS merchants (
  id BIGINT PRIMARY KEY,
  balance BIGINT NOT NULL,
  updated_at TIMESTAMP DEFAULT now()
);

-- Create transactions table
CREATE TABLE IF NOT EXISTS transactions (
  id UUID PRIMARY KEY,
  merchant_id BIGINT NOT NULL,
  amount BIGINT NOT NULL,
  status TEXT NOT NULL DEFAULT 'PENDING',
  created_at TIMESTAMP DEFAULT now(),
  updated_at TIMESTAMP DEFAULT now(),
  FOREIGN KEY (merchant_id) REFERENCES merchants(id)
);

-- Create index untuk query performance
CREATE INDEX IF NOT EXISTS idx_transactions_merchant_id ON transactions(merchant_id);
CREATE INDEX IF NOT EXISTS idx_transactions_status ON transactions(status);
CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON transactions(created_at);

-- Insert default merchant jika belum ada
INSERT INTO merchants (id, balance) 
VALUES (1, 1000000) 
ON CONFLICT (id) DO NOTHING;
`

func RunMigrations(db *sql.DB) error {
	log.Println("Starting database migrations...")

	if _, err := db.Exec(migrationSchema); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}

func CheckDatabaseExists(db *sql.DB) error {
	if err := db.Ping(); err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}
	log.Println("Database connection verified")
	return nil
}

func VerifyTablesExist(db *sql.DB) error {
	tables := []string{"merchants", "transactions"}

	for _, table := range tables {
		query := `
			SELECT EXISTS (
				SELECT 1 FROM information_schema.tables 
				WHERE table_name = $1
			)
		`
		var exists bool
		if err := db.QueryRow(query, table).Scan(&exists); err != nil {
			return fmt.Errorf("failed to check table %s: %w", table, err)
		}

		if !exists {
			return fmt.Errorf("table %s does not exist", table)
		}
		log.Printf("Table '%s' verified", table)
	}

	return nil
}
