package delivery

import (
	"net/http"
	"strconv"

	"pt-xyz/internal/limit/usecase"
	"pt-xyz/internal/shared/response"

	"github.com/gin-gonic/gin"
)

type LimitHandler struct {
	useCase usecase.LimitUseCase
}

func NewLimitHandler(useCase usecase.LimitUseCase) *LimitHandler {
	return &LimitHandler{useCase: useCase}
}

func (h *LimitHandler) GetLimits(c *gin.Context) {
	customerID := c.GetString("customer_id")

	limits, err := h.useCase.GetCustomerLimits(customerID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Credit limits retrieved successfully", limits)
}

func (h *LimitHandler) GetAvailableLimit(c *gin.Context) {
	customerID := c.GetString("customer_id")

	tenorStr := c.Param("tenor")
	tenor, err := strconv.Atoi(tenorStr)
	if err != nil {
		response.BadRequest(c, "Invalid tenor parameter")
		return
	}

	availableLimit, err := h.useCase.GetAvailableLimit(customerID, tenor)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Available limit retrieved successfully", availableLimit)
}

func (h *LimitHandler) RegisterRoutes(router *gin.RouterGroup) {
	limits := router.Group("/limits")
	{
		limits.GET("", h.GetLimits)
		limits.GET("/available/:tenor", h.GetAvailableLimit)
	}
}
