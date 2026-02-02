package usecase

import (
	"errors"
	"fmt"

	"pt-xyz/internal/limit/repository"
	"pt-xyz/internal/transaction/domain"
	transactionrepo "pt-xyz/internal/transaction/repository"

	"github.com/jmoiron/sqlx"
)

type TransactionUseCase interface {
	CreateTransaction(customerID string, req *domain.CreateTransactionRequest) (*domain.TransactionResponse, error)
	GetTransaction(customerID, transactionID string) (*domain.TransactionResponse, error)
	GetCustomerTransactions(customerID string, page, limit int) (*domain.TransactionListResponse, error)
}

type transactionUseCase struct {
	db              *sqlx.DB
	transactionRepo transactionrepo.TransactionRepository
	limitRepo       repository.LimitRepository
}

func NewTransactionUseCase(
	db *sqlx.DB,
	transactionRepo transactionrepo.TransactionRepository,
	limitRepo repository.LimitRepository,
) TransactionUseCase {
	return &transactionUseCase{
		db:              db,
		transactionRepo: transactionRepo,
		limitRepo:       limitRepo,
	}
}

func (uc *transactionUseCase) CreateTransaction(customerID string, req *domain.CreateTransactionRequest) (*domain.TransactionResponse, error) {
	totalAmount := req.OTR + req.AdminFee
	if req.InstallmentAmount*float64(req.Tenor) < totalAmount {
		return nil, errors.New("total installment amount is less than OTR + admin fee")
	}

	tx, err := uc.db.Beginx()
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	creditLimit, err := uc.limitRepo.GetByCustomerIDForUpdate(tx, customerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get credit limit: %w", err)
	}

	var availableLimit float64
	switch req.Tenor {
	case 1:
		availableLimit = creditLimit.AvailableTenor1
	case 2:
		availableLimit = creditLimit.AvailableTenor2
	case 3:
		availableLimit = creditLimit.AvailableTenor3
	case 6:
		availableLimit = creditLimit.AvailableTenor6
	default:
		return nil, errors.New("invalid tenor")
	}

	if availableLimit < totalAmount {
		return nil, fmt.Errorf("insufficient credit limit. Available: %.2f, Required: %.2f", availableLimit, totalAmount)
	}

	err = uc.limitRepo.DeductLimit(tx, customerID, req.Tenor, totalAmount)
	if err != nil {
		return nil, fmt.Errorf("failed to deduct limit: %w", err)
	}

	transaction := &domain.Transaction{
		CustomerID:        customerID,
		AssetName:         req.AssetName,
		OTR:               req.OTR,
		AdminFee:          req.AdminFee,
		InstallmentAmount: req.InstallmentAmount,
		InterestAmount:    req.InterestAmount,
		Tenor:             req.Tenor,
	}

	err = uc.transactionRepo.Create(tx, transaction)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &domain.TransactionResponse{
		ID:                transaction.ID,
		CustomerID:        transaction.CustomerID,
		ContractNumber:    transaction.ContractNumber,
		AssetName:         transaction.AssetName,
		OTR:               transaction.OTR,
		AdminFee:          transaction.AdminFee,
		InstallmentAmount: transaction.InstallmentAmount,
		InterestAmount:    transaction.InterestAmount,
		Tenor:             transaction.Tenor,
		Status:            transaction.Status,
		CreatedAt:         transaction.CreatedAt,
	}, nil
}

func (uc *transactionUseCase) GetTransaction(customerID, transactionID string) (*domain.TransactionResponse, error) {
	transaction, err := uc.transactionRepo.GetByID(transactionID)
	if err != nil {
		return nil, err
	}

	if transaction.CustomerID != customerID {
		return nil, errors.New("transaction not found")
	}

	return &domain.TransactionResponse{
		ID:                transaction.ID,
		CustomerID:        transaction.CustomerID,
		ContractNumber:    transaction.ContractNumber,
		AssetName:         transaction.AssetName,
		OTR:               transaction.OTR,
		AdminFee:          transaction.AdminFee,
		InstallmentAmount: transaction.InstallmentAmount,
		InterestAmount:    transaction.InterestAmount,
		Tenor:             transaction.Tenor,
		Status:            transaction.Status,
		CreatedAt:         transaction.CreatedAt,
	}, nil
}

func (uc *transactionUseCase) GetCustomerTransactions(customerID string, page, limit int) (*domain.TransactionListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	transactions, err := uc.transactionRepo.GetByCustomerID(customerID, limit, offset)
	if err != nil {
		return nil, err
	}

	total, err := uc.transactionRepo.CountByCustomerID(customerID)
	if err != nil {
		return nil, err
	}

	var transactionResponses []domain.TransactionResponse
	for _, t := range transactions {
		transactionResponses = append(transactionResponses, domain.TransactionResponse{
			ID:                t.ID,
			CustomerID:        t.CustomerID,
			ContractNumber:    t.ContractNumber,
			AssetName:         t.AssetName,
			OTR:               t.OTR,
			AdminFee:          t.AdminFee,
			InstallmentAmount: t.InstallmentAmount,
			InterestAmount:    t.InterestAmount,
			Tenor:             t.Tenor,
			Status:            t.Status,
			CreatedAt:         t.CreatedAt,
		})
	}

	return &domain.TransactionListResponse{
		Transactions: transactionResponses,
		Total:        total,
	}, nil
}
