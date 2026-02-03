package repository

import (
	"context"
	"database/sql"
)

type MerchantRepository struct {
	DB *sql.DB
}

func (r *MerchantRepository) GetBalanceForUpdate(ctx context.Context, tx *sql.Tx) (int64, error) {
	var balance int64
	err := tx.QueryRowContext(
		ctx,
		"SELECT balance FROM merchants WHERE id = 1 FOR UPDATE",
	).Scan(&balance)
	return balance, err
}

func (r *MerchantRepository) DeductBalance(ctx context.Context, tx *sql.Tx, amount int64) error {
	_, err := tx.ExecContext(
		ctx,
		"UPDATE merchants SET balance = balance - $1 WHERE id = 1",
		amount,
	)
	return err
}

func (r *MerchantRepository) AddBalance(ctx context.Context, tx *sql.Tx, amount int64) error {
	_, err := tx.ExecContext(
		ctx,
		"UPDATE merchants SET balance = balance + $1 WHERE id = 1",
		amount,
	)
	return err
}
