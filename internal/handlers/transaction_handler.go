package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/payments-company/tx-manager/internal/models"
	"github.com/payments-company/tx-manager/internal/services"
)

type TransactionHandler struct {
	service services.TransactionService
}

func NewTransactionHandler(service services.TransactionService) *TransactionHandler {
	return &TransactionHandler{service: service}
}

func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	var req models.TransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request payload",
			"details": err.Error(),
		})
		return
	}

	response, err := h.service.ProcessTransaction(&req)
	if err != nil {
		if response != nil {
			statusCode := http.StatusUnprocessableEntity
			if response.Status == models.StatusDeclined {
				statusCode = http.StatusPaymentRequired
			}
			c.JSON(statusCode, gin.H{
				"error":       "Transaction processing failed",
				"details":     err.Error(),
				"transaction": response,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to process transaction",
			"details": err.Error(),
		})
		return
	}

	statusCode := http.StatusCreated
	if response.Status == models.StatusDeclined {
		statusCode = http.StatusPaymentRequired
	}

	c.JSON(statusCode, response)
}

func (h *TransactionHandler) GetTransaction(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Transaction ID is required",
		})
		return
	}

	response, err := h.service.GetTransaction(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Transaction not found",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *TransactionHandler) GetTransactionHistory(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Transaction ID is required",
		})
		return
	}

	logs, err := h.service.GetTransactionHistory(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Transaction history not found",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"transaction_id": id,
		"history":        logs,
		"count":          len(logs),
	})
}

func (h *TransactionHandler) ListTransactions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	merchantID := c.Query("merchant_id")

	var transactions []models.TransactionResponse
	var total int64
	var err error

	if merchantID != "" {
		transactions, total, err = h.service.ListTransactionsByMerchant(merchantID, page, pageSize)
	} else {
		transactions, total, err = h.service.ListTransactions(page, pageSize)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to list transactions",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      transactions,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}
