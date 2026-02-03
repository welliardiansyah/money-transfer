package repository

import (
	"context"
	"database/sql"
)

type TransactionRepository struct {
	DB *sql.DB
}

func (r *TransactionRepository) Create(ctx context.Context, tx *sql.Tx, id string, amount int64) error {
	_, err := tx.ExecContext(
		ctx,
		"INSERT INTO transactions (id, merchant_id, amount, status) VALUES ($1, 1, $2, 'PENDING')",
		id, amount,
	)
	return err
}

func (r *TransactionRepository) UpdateStatus(ctx context.Context, tx *sql.Tx, id, status string) error {
	_, err := tx.ExecContext(
		ctx,
		"UPDATE transactions SET status=$1 WHERE id=$2",
		status, id,
	)
	return err
}

func (r *TransactionRepository) GetAmount(ctx context.Context, tx *sql.Tx, id string) (int64, error) {
	var amount int64
	err := tx.QueryRowContext(
		ctx,
		"SELECT amount FROM transactions WHERE id=$1",
		id,
	).Scan(&amount)
	return amount, err
}
