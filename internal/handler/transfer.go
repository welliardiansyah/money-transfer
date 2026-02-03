package handler

import (
	"net/http"

	"money-transfer/internal/dto"
	"money-transfer/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Transfer handles POST /transfer request
// @Summary Transfer money
// @Description Process a money transfer request
// @Accept json
// @Produce json
// @Param request body dto.TransferRequest true "Transfer request"
// @Success 202 {object} dto.TransferResponse
// @Failure 400 {object} dto.ErrorResponse
// @Router /transfer [post]
func Transfer(c *gin.Context) {
	var req dto.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrInvalidRequest.Error(),
		})
		return
	}

	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	txID := uuid.New()
	if err := service.ProcessTransfer(txID, req.Amount); err != nil {
		statusCode := http.StatusBadRequest
		if err.Error() == dto.ErrInsufficientBalance.Error() {
			statusCode = http.StatusPaymentRequired
		}
		c.JSON(statusCode, dto.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, dto.TransferResponse{
		TransactionID: txID.String(),
		Status:        "PENDING",
	})
}
