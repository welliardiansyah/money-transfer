package dto

// Example file untuk menunjukkan penggunaan DTO

/*
CONTOH 1: Transfer Request
========================

Request dari client:
POST /transfer
Content-Type: application/json

{
  "amount": 5000
}

Parsing di handler:
var req dto.TransferRequest
if err := c.ShouldBindJSON(&req); err != nil {
    c.JSON(http.StatusBadRequest, dto.ErrorResponse{
        Error: dto.ErrInvalidRequest.Error(),
    })
    return
}

Validasi:
if err := req.Validate(); err != nil {
    c.JSON(http.StatusBadRequest, dto.ErrorResponse{
        Error: err.Error(),
    })
    return
}


CONTOH 2: Transfer Response (Success)
====================================

Response ke client:
HTTP/1.1 202 Accepted
Content-Type: application/json

{
  "transaction_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "PENDING"
}

Dibuat di handler:
c.JSON(http.StatusAccepted, dto.TransferResponse{
    TransactionID: txID.String(),
    Status:        "PENDING",
})


CONTOH 3: Error Response
=======================

Response ke client:
HTTP/1.1 402 Payment Required
Content-Type: application/json

{
  "error": "insufficient balance"
}

Dibuat di handler:
c.JSON(http.StatusPaymentRequired, dto.ErrorResponse{
    Error: dto.ErrInsufficientBalance.Error(),
})


CONTOH 4: Invalid Request
========================

Request dari client:
POST /transfer
Content-Type: application/json

{
  "amount": -1000
}

Response:
HTTP/1.1 400 Bad Request
Content-Type: application/json

{
  "error": "invalid amount: must be greater than 0"
}


CONTOH 5: Internal Data Transfer
===============================

Di service layer:
func ProcessTransfer(txID uuid.UUID, amount int64) error {
    // Menggunakan TransactionData untuk internal communication
    txData := dto.TransactionData{
        ID:        txID.String(),
        MerchantID: 1,
        Amount:    amount,
        Status:    "PENDING",
    }
    
    // Pass ke repository
    return trxRepo.Create(ctx, tx, txData)
}


CONTOH 6: Queue Message
======================

Enqueue ke Redis:
msg := dto.QueueMessage{
    TransactionID: txID.String(),
    MerchantID:    1,
    Amount:        amount,
}

jsonMsg, _ := json.Marshal(msg)
redis.Enqueue(string(jsonMsg))

Dequeue dari Redis:
msgStr, _ := redis.Dequeue()
var msg dto.QueueMessage
json.Unmarshal([]byte(msgStr), &msg)


CONTOH 7: Health Check Response
==============================

Response:
HTTP/1.1 200 OK
Content-Type: application/json

{
  "status": "healthy",
  "database": "connected",
  "redis": "connected"
}

Dibuat di handler:
c.JSON(http.StatusOK, dto.HealthCheckResponse{
    Status:   "healthy",
    Database: "connected",
    Redis:    "connected",
})


CONTOH 8: Transaction Status Response
====================================

Response:
HTTP/1.1 200 OK
Content-Type: application/json

{
  "transaction_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "SUCCESS",
  "amount": 5000,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:05Z"
}

Dibuat di handler:
c.JSON(http.StatusOK, dto.TransactionStatusResponse{
    TransactionID: txID,
    Status:        "SUCCESS",
    Amount:        5000,
    CreatedAt:     createdAt.Format(time.RFC3339),
    UpdatedAt:     updatedAt.Format(time.RFC3339),
})
*/
