package usecase

import (
	"errors"

	"pt-xyz/internal/limit/domain"
	"pt-xyz/internal/limit/repository"
)

type LimitUseCase interface {
	GetCustomerLimits(customerID string) (*domain.CreditLimitResponse, error)
	GetAvailableLimit(customerID string, tenor int) (*domain.AvailableLimitResponse, error)
}

type limitUseCase struct {
	repo repository.LimitRepository
}

func NewLimitUseCase(repo repository.LimitRepository) LimitUseCase {
	return &limitUseCase{repo: repo}
}

func (uc *limitUseCase) GetCustomerLimits(customerID string) (*domain.CreditLimitResponse, error) {
	limit, err := uc.repo.GetByCustomerID(customerID)
	if err != nil {
		return nil, err
	}

	return &domain.CreditLimitResponse{
		CustomerID:      limit.CustomerID,
		Tenor1Month:     limit.Tenor1Month,
		Tenor2Month:     limit.Tenor2Month,
		Tenor3Month:     limit.Tenor3Month,
		Tenor6Month:     limit.Tenor6Month,
		AvailableTenor1: limit.AvailableTenor1,
		AvailableTenor2: limit.AvailableTenor2,
		AvailableTenor3: limit.AvailableTenor3,
		AvailableTenor6: limit.AvailableTenor6,
		CreatedAt:       limit.CreatedAt,
		UpdatedAt:       limit.UpdatedAt,
	}, nil
}

func (uc *limitUseCase) GetAvailableLimit(customerID string, tenor int) (*domain.AvailableLimitResponse, error) {
	if tenor != 1 && tenor != 2 && tenor != 3 && tenor != 6 {
		return nil, errors.New("invalid tenor, must be 1, 2, 3, or 6")
	}

	limit, err := uc.repo.GetByCustomerID(customerID)
	if err != nil {
		return nil, err
	}

	var totalLimit, availableLimit float64

	switch tenor {
	case 1:
		totalLimit = limit.Tenor1Month
		availableLimit = limit.AvailableTenor1
	case 2:
		totalLimit = limit.Tenor2Month
		availableLimit = limit.AvailableTenor2
	case 3:
		totalLimit = limit.Tenor3Month
		availableLimit = limit.AvailableTenor3
	case 6:
		totalLimit = limit.Tenor6Month
		availableLimit = limit.AvailableTenor6
	}

	return &domain.AvailableLimitResponse{
		Tenor:          tenor,
		TotalLimit:     totalLimit,
		AvailableLimit: availableLimit,
		UsedLimit:      totalLimit - availableLimit,
	}, nil
}
