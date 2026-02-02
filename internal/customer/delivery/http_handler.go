package delivery

import (
	"net/http"
	"pt-xyz/internal/customer/domain"
	"pt-xyz/internal/customer/usecase"
	"pt-xyz/internal/shared/response"

	"github.com/gin-gonic/gin"
)

type CustomerHandler struct {
	useCase    usecase.CustomerUseCase
	bcryptCost int
}

func NewCustomerHandler(useCase usecase.CustomerUseCase, bcryptCost int) *CustomerHandler {
	return &CustomerHandler{
		useCase:    useCase,
		bcryptCost: bcryptCost,
	}
}

func (h *CustomerHandler) GetProfile(c *gin.Context) {
	customerID := c.GetString("customer_id")

	profile, err := h.useCase.GetProfile(customerID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Profile retrieved successfully", profile)
}

func (h *CustomerHandler) UpdateProfile(c *gin.Context) {
	customerID := c.GetString("customer_id")

	var req domain.UpdateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body")
		return
	}

	profile, err := h.useCase.UpdateProfile(customerID, &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Profile updated successfully", profile)
}

func (h *CustomerHandler) RegisterRoutes(router *gin.RouterGroup) {
	customer := router.Group("/customers")
	{
		customer.GET("/me", h.GetProfile)
		customer.PUT("/me", h.UpdateProfile)
	}
}
