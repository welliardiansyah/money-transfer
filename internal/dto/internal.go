package dto

type TransactionData struct {
	ID         string
	MerchantID int64
	Amount     int64
	Status     string
}

type MerchantData struct {
	ID        int64
	Balance   int64
	UpdatedAt string
}

type QueueMessage struct {
	TransactionID string `json:"transaction_id"`
	MerchantID    int64  `json:"merchant_id"`
	Amount        int64  `json:"amount"`
}
