package service

import (
	"context"

	"money-transfer/internal/db"
	"money-transfer/internal/dto"
	"money-transfer/internal/redis"
	"money-transfer/internal/repository"

	"github.com/google/uuid"
)

func ProcessTransfer(txID uuid.UUID, amount int64) error {
	ctx := context.Background()
	tx, err := db.DB.BeginTx(ctx, nil)
	if err != nil {
		return dto.ErrDatabaseError
	}
	defer tx.Rollback()

	merchantRepo := repository.MerchantRepository{DB: db.DB}
	trxRepo := repository.TransactionRepository{DB: db.DB}

	balance, err := merchantRepo.GetBalanceForUpdate(ctx, tx)
	if err != nil {
		return dto.ErrDatabaseError
	}

	if balance < amount {
		return dto.ErrInsufficientBalance
	}

	if err := merchantRepo.DeductBalance(ctx, tx, amount); err != nil {
		return dto.ErrDatabaseError
	}

	if err := trxRepo.Create(ctx, tx, txID.String(), amount); err != nil {
		return dto.ErrDatabaseError
	}

	if err := tx.Commit(); err != nil {
		return dto.ErrDatabaseError
	}

	if err := redis.Enqueue(txID.String()); err != nil {
		return dto.ErrRedisError
	}

	return nil
}
