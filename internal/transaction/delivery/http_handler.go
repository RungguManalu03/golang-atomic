package delivery

import (
	"net/http"
	"strconv"

	"pt-xyz/internal/shared/response"
	"pt-xyz/internal/transaction/domain"
	"pt-xyz/internal/transaction/usecase"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	useCase usecase.TransactionUseCase
}

func NewTransactionHandler(useCase usecase.TransactionUseCase) *TransactionHandler {
	return &TransactionHandler{useCase: useCase}
}

func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	customerID := c.GetString("customer_id")

	var req domain.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body")
		return
	}

	transaction, err := h.useCase.CreateTransaction(customerID, &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Transaction created successfully", transaction)
}

func (h *TransactionHandler) GetTransactions(c *gin.Context) {
	customerID := c.GetString("customer_id")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	transactions, err := h.useCase.GetCustomerTransactions(customerID, page, limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Transactions retrieved successfully", transactions)
}

func (h *TransactionHandler) GetTransaction(c *gin.Context) {
	customerID := c.GetString("customer_id")
	transactionID := c.Param("id")

	transaction, err := h.useCase.GetTransaction(customerID, transactionID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Transaction retrieved successfully", transaction)
}

func (h *TransactionHandler) RegisterRoutes(router *gin.RouterGroup) {
	transactions := router.Group("/transactions")
	{
		transactions.POST("", h.CreateTransaction)
		transactions.GET("", h.GetTransactions)
		transactions.GET("/:id", h.GetTransaction)
	}
}
