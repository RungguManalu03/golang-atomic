package delivery

import (
	"net/http"

	authdomain "pt-xyz/internal/auth/domain"
	authusecase "pt-xyz/internal/auth/usecase"
	customerdomain "pt-xyz/internal/customer/domain"
	customerusecase "pt-xyz/internal/customer/usecase"
	"pt-xyz/internal/shared/response"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authUseCase     authusecase.AuthUseCase
	customerUseCase customerusecase.CustomerUseCase
	bcryptCost      int
}

func NewAuthHandler(
	authUseCase authusecase.AuthUseCase,
	customerUseCase customerusecase.CustomerUseCase,
	bcryptCost int,
) *AuthHandler {
	return &AuthHandler{
		authUseCase:     authUseCase,
		customerUseCase: customerUseCase,
		bcryptCost:      bcryptCost,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req customerdomain.CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body")
		return
	}

	customer, err := h.customerUseCase.Register(&req, h.bcryptCost)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Registration successful", customer)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req authdomain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body")
		return
	}

	loginResp, err := h.authUseCase.Login(&req)
	if err != nil {
		response.Unauthorized(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Login successful", loginResp)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req authdomain.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body")
		return
	}

	loginResp, err := h.authUseCase.RefreshToken(req.RefreshToken)
	if err != nil {
		response.Unauthorized(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Token refreshed successfully", loginResp)
}

func (h *AuthHandler) RegisterRoutes(router *gin.RouterGroup) {
	auth := router.Group("/auth")
	{
		auth.POST("/register", h.Register)
		auth.POST("/login", h.Login)
		auth.POST("/refresh", h.RefreshToken)
	}
}
