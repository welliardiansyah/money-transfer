package dto

import "errors"

var (
	ErrInvalidAmount      = errors.New("invalid amount: must be greater than 0")
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrInvalidRequest     = errors.New("invalid request")
	ErrDatabaseError      = errors.New("database error")
	ErrRedisError         = errors.New("redis error")
	ErrTransactionNotFound = errors.New("transaction not found")
)
