package dto

type TransferRequest struct {
	Amount int64 `json:"amount" binding:"required,gt=0"`
}

func (r *TransferRequest) Validate() error {
	if r.Amount <= 0 {
		return ErrInvalidAmount
	}
	return nil
}
