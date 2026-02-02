package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pt-xyz/internal/transaction/domain"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type TransactionRepository interface {
	Create(tx *sqlx.Tx, transaction *domain.Transaction) error
	GetByID(id string) (*domain.Transaction, error)
	GetByCustomerID(customerID string, limit, offset int) ([]domain.Transaction, error)
	CountByCustomerID(customerID string) (int, error)
	Update(transaction *domain.Transaction) error
}

type transactionRepository struct {
	db *sqlx.DB
}

func NewTransactionRepository(db *sqlx.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Create(tx *sqlx.Tx, transaction *domain.Transaction) error {
	transaction.ID = uuid.New().String()
	transaction.CreatedAt = time.Now()
	transaction.UpdatedAt = time.Now()
	transaction.Status = domain.TransactionStatusPending

	transaction.ContractNumber = generateContractNumber()

	query := `
		INSERT INTO transactions (
			id, customer_id, contract_number, asset_name, otr, admin_fee,
			installment_amount, interest_amount, tenor, status, created_at, updated_at
		) VALUES (
			:id, :customer_id, :contract_number, :asset_name, :otr, :admin_fee,
			:installment_amount, :interest_amount, :tenor, :status, :created_at, :updated_at
		)
	`

	_, err := tx.NamedExec(query, transaction)
	return err
}

func (r *transactionRepository) GetByID(id string) (*domain.Transaction, error) {
	var transaction domain.Transaction
	query := `SELECT * FROM transactions WHERE id = $1`

	err := r.db.Get(&transaction, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("transaction not found")
		}
		return nil, err
	}

	return &transaction, nil
}

func (r *transactionRepository) GetByCustomerID(customerID string, limit, offset int) ([]domain.Transaction, error) {
	var transactions []domain.Transaction
	query := `
		SELECT * FROM transactions 
		WHERE customer_id = $1 
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	err := r.db.Select(&transactions, query, customerID, limit, offset)
	if err != nil {
		return nil, err
	}

	return transactions, nil
}

func (r *transactionRepository) CountByCustomerID(customerID string) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM transactions WHERE customer_id = $1`

	err := r.db.Get(&count, query, customerID)
	return count, err
}

func (r *transactionRepository) Update(transaction *domain.Transaction) error {
	transaction.UpdatedAt = time.Now()

	query := `
		UPDATE transactions SET
			status = :status,
			updated_at = :updated_at
		WHERE id = :id
	`

	result, err := r.db.NamedExec(query, transaction)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("transaction not found")
	}

	return nil
}

func generateContractNumber() string {
	now := time.Now()
	dateStr := now.Format("20060102")
	randomStr := uuid.New().String()[:5]
	return fmt.Sprintf("TRX-%s-%s", dateStr, randomStr)
}
