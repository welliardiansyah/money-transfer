package model

import "time"

type Merchant struct {
	ID        int64
	Balance   int64
	UpdatedAt time.Time
}

type Transaction struct {
	ID         string
	MerchantID int64
	Amount     int64
	Status     string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
