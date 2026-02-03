package dto

type TransferResponse struct {
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type TransactionStatusResponse struct {
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
	Amount        int64  `json:"amount"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

type MerchantBalanceResponse struct {
	MerchantID int64 `json:"merchant_id"`
	Balance    int64 `json:"balance"`
}

type HealthCheckResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Redis    string `json:"redis"`
}
