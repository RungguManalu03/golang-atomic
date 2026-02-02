package usecase

import (
	"errors"
	"pt-xyz/internal/customer/domain"
	"pt-xyz/internal/customer/repository"
	"pt-xyz/internal/shared/security"
	"time"
)

type CustomerUseCase interface {
	Register(req *domain.CreateCustomerRequest, bcryptCost int) (*domain.CustomerResponse, error)
	GetProfile(customerID string) (*domain.CustomerResponse, error)
	UpdateProfile(customerID string, req *domain.UpdateCustomerRequest) (*domain.CustomerResponse, error)
}

type customerUseCase struct {
	repo repository.CustomerRepository
}

func NewCustomerUseCase(repo repository.CustomerRepository) CustomerUseCase {
	return &customerUseCase{repo: repo}
}

func (uc *customerUseCase) Register(req *domain.CreateCustomerRequest, bcryptCost int) (*domain.CustomerResponse, error) {
	if !security.ValidateNIK(req.NIK) {
		return nil, errors.New("invalid NIK format")
	}

	existing, _ := uc.repo.GetByNIK(req.NIK)
	if existing != nil {
		return nil, errors.New("NIK already registered")
	}

	existingEmail, _ := uc.repo.GetByEmail(req.Email)
	if existingEmail != nil {
		return nil, errors.New("email already registered")
	}

	if err := security.ValidatePassword(req.Password); err != nil {
		return nil, errors.New("password does not meet security requirements: minimum 8 characters with uppercase, lowercase, and number")
	}

	hashedPassword, err := security.HashPassword(req.Password, bcryptCost)
	if err != nil {
		return nil, errors.New("failed to process password")
	}

	birthDate, err := time.Parse("2006-01-02", req.BirthDate)
	if err != nil {
		return nil, errors.New("invalid birth date format, use YYYY-MM-DD")
	}

	customer := &domain.Customer{
		NIK:          req.NIK,
		FullName:     security.SanitizeString(req.FullName),
		LegalName:    security.SanitizeString(req.LegalName),
		BirthPlace:   security.SanitizeString(req.BirthPlace),
		BirthDate:    birthDate,
		Salary:       req.Salary,
		KTPPhoto:     req.KTPPhoto,
		SelfiePhoto:  req.SelfiePhoto,
		PasswordHash: hashedPassword,
		Email:        req.Email,
		PhoneNumber:  req.PhoneNumber,
	}

	if err := uc.repo.Create(customer); err != nil {
		return nil, err
	}

	return &domain.CustomerResponse{
		ID:          customer.ID,
		NIK:         customer.NIK,
		FullName:    customer.FullName,
		LegalName:   customer.LegalName,
		BirthPlace:  customer.BirthPlace,
		BirthDate:   customer.BirthDate,
		Salary:      customer.Salary,
		Email:       customer.Email,
		PhoneNumber: customer.PhoneNumber,
		IsActive:    customer.IsActive,
		CreatedAt:   customer.CreatedAt,
	}, nil
}

func (uc *customerUseCase) GetProfile(customerID string) (*domain.CustomerResponse, error) {
	customer, err := uc.repo.GetByID(customerID)
	if err != nil {
		return nil, err
	}

	return &domain.CustomerResponse{
		ID:          customer.ID,
		NIK:         customer.NIK,
		FullName:    customer.FullName,
		LegalName:   customer.LegalName,
		BirthPlace:  customer.BirthPlace,
		BirthDate:   customer.BirthDate,
		Salary:      customer.Salary,
		Email:       customer.Email,
		PhoneNumber: customer.PhoneNumber,
		IsActive:    customer.IsActive,
		CreatedAt:   customer.CreatedAt,
	}, nil
}

func (uc *customerUseCase) UpdateProfile(customerID string, req *domain.UpdateCustomerRequest) (*domain.CustomerResponse, error) {
	customer, err := uc.repo.GetByID(customerID)
	if err != nil {
		return nil, err
	}

	if req.FullName != "" {
		customer.FullName = security.SanitizeString(req.FullName)
	}
	if req.Email != "" {
		customer.Email = req.Email
	}
	if req.PhoneNumber != "" {
		customer.PhoneNumber = req.PhoneNumber
	}
	if req.Salary > 0 {
		customer.Salary = req.Salary
	}

	if err := uc.repo.Update(customer); err != nil {
		return nil, err
	}

	return &domain.CustomerResponse{
		ID:          customer.ID,
		NIK:         customer.NIK,
		FullName:    customer.FullName,
		LegalName:   customer.LegalName,
		BirthPlace:  customer.BirthPlace,
		BirthDate:   customer.BirthDate,
		Salary:      customer.Salary,
		Email:       customer.Email,
		PhoneNumber: customer.PhoneNumber,
		IsActive:    customer.IsActive,
		CreatedAt:   customer.CreatedAt,
	}, nil
}
