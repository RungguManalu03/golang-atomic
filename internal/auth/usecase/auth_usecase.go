package usecase

import (
	"errors"
	"time"

	authdomain "pt-xyz/internal/auth/domain"
	"pt-xyz/internal/customer/repository"
	"pt-xyz/internal/shared/middleware"
	"pt-xyz/internal/shared/security"

	"github.com/golang-jwt/jwt/v5"
)

type AuthUseCase interface {
	Login(req *authdomain.LoginRequest) (*authdomain.LoginResponse, error)
	RefreshToken(refreshToken string) (*authdomain.LoginResponse, error)
}

type authUseCase struct {
	customerRepo  repository.CustomerRepository
	jwtSecret     string
	jwtExpiry     time.Duration
	refreshExpiry time.Duration
}

func NewAuthUseCase(
	customerRepo repository.CustomerRepository,
	jwtSecret string,
	jwtExpiry time.Duration,
	refreshExpiry time.Duration,
) AuthUseCase {
	return &authUseCase{
		customerRepo:  customerRepo,
		jwtSecret:     jwtSecret,
		jwtExpiry:     jwtExpiry,
		refreshExpiry: refreshExpiry,
	}
}

func (uc *authUseCase) Login(req *authdomain.LoginRequest) (*authdomain.LoginResponse, error) {
	customer, err := uc.customerRepo.GetByNIK(req.NIK)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if !customer.IsActive {
		return nil, errors.New("account is inactive")
	}

	if !security.CheckPasswordHash(req.Password, customer.PasswordHash) {
		return nil, errors.New("invalid credentials")
	}

	accessToken, err := uc.generateToken(customer.ID, customer.NIK, uc.jwtExpiry)
	if err != nil {
		return nil, errors.New("failed to generate access token")
	}

	refreshToken, err := uc.generateToken(customer.ID, customer.NIK, uc.refreshExpiry)
	if err != nil {
		return nil, errors.New("failed to generate refresh token")
	}

	return &authdomain.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(uc.jwtExpiry.Seconds()),
	}, nil
}

func (uc *authUseCase) RefreshToken(refreshToken string) (*authdomain.LoginResponse, error) {
	token, err := jwt.ParseWithClaims(refreshToken, &middleware.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(uc.jwtSecret), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid refresh token")
	}

	claims, ok := token.Claims.(*middleware.JWTClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	customer, err := uc.customerRepo.GetByID(claims.CustomerID)
	if err != nil || !customer.IsActive {
		return nil, errors.New("invalid customer")
	}

	newAccessToken, err := uc.generateToken(customer.ID, customer.NIK, uc.jwtExpiry)
	if err != nil {
		return nil, errors.New("failed to generate access token")
	}

	newRefreshToken, err := uc.generateToken(customer.ID, customer.NIK, uc.refreshExpiry)
	if err != nil {
		return nil, errors.New("failed to generate refresh token")
	}

	return &authdomain.LoginResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(uc.jwtExpiry.Seconds()),
	}, nil
}

func (uc *authUseCase) generateToken(customerID, nik string, expiry time.Duration) (string, error) {
	now := time.Now()
	claims := middleware.JWTClaims{
		CustomerID: customerID,
		NIK:        nik,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(uc.jwtSecret))
}
