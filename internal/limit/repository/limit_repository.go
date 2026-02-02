package repository

import (
	"database/sql"
	"errors"
	"time"

	"pt-xyz/internal/limit/domain"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type LimitRepository interface {
	Create(limit *domain.CreditLimit) error
	GetByCustomerID(customerID string) (*domain.CreditLimit, error)
	GetByCustomerIDForUpdate(tx *sqlx.Tx, customerID string) (*domain.CreditLimit, error)
	UpdateAvailableLimit(tx *sqlx.Tx, limit *domain.CreditLimit) error
	DeductLimit(tx *sqlx.Tx, customerID string, tenor int, amount float64) error
}

type limitRepository struct {
	db *sqlx.DB
}

func NewLimitRepository(db *sqlx.DB) LimitRepository {
	return &limitRepository{db: db}
}

func (r *limitRepository) Create(limit *domain.CreditLimit) error {
	limit.ID = uuid.New().String()
	limit.CreatedAt = time.Now()
	limit.UpdatedAt = time.Now()

	// Initialize available limits equal to total limits
	limit.AvailableTenor1 = limit.Tenor1Month
	limit.AvailableTenor2 = limit.Tenor2Month
	limit.AvailableTenor3 = limit.Tenor3Month
	limit.AvailableTenor6 = limit.Tenor6Month

	query := `
		INSERT INTO credit_limits (
			id, customer_id, tenor_1_month, tenor_2_month, tenor_3_month, tenor_6_month,
			available_tenor_1, available_tenor_2, available_tenor_3, available_tenor_6,
			created_at, updated_at
		) VALUES (
			:id, :customer_id, :tenor_1_month, :tenor_2_month, :tenor_3_month, :tenor_6_month,
			:available_tenor_1, :available_tenor_2, :available_tenor_3, :available_tenor_6,
			:created_at, :updated_at
		)
	`

	_, err := r.db.NamedExec(query, limit)
	return err
}

func (r *limitRepository) GetByCustomerID(customerID string) (*domain.CreditLimit, error) {
	var limit domain.CreditLimit
	query := `SELECT * FROM credit_limits WHERE customer_id = $1`

	err := r.db.Get(&limit, query, customerID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("credit limit not found")
		}
		return nil, err
	}

	return &limit, nil
}

// GetByCustomerIDForUpdate gets credit limit with row-level lock for transaction safety
func (r *limitRepository) GetByCustomerIDForUpdate(tx *sqlx.Tx, customerID string) (*domain.CreditLimit, error) {
	var limit domain.CreditLimit
	// SELECT FOR UPDATE locks the row until transaction commits/rollbacks
	query := `SELECT * FROM credit_limits WHERE customer_id = $1 FOR UPDATE`

	err := tx.Get(&limit, query, customerID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("credit limit not found")
		}
		return nil, err
	}

	return &limit, nil
}

func (r *limitRepository) UpdateAvailableLimit(tx *sqlx.Tx, limit *domain.CreditLimit) error {
	limit.UpdatedAt = time.Now()

	query := `
		UPDATE credit_limits SET
			available_tenor_1 = :available_tenor_1,
			available_tenor_2 = :available_tenor_2,
			available_tenor_3 = :available_tenor_3,
			available_tenor_6 = :available_tenor_6,
			updated_at = :updated_at
		WHERE customer_id = :customer_id
	`

	result, err := tx.NamedExec(query, limit)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("credit limit not found")
	}

	return nil
}

// DeductLimit deducts amount from specific tenor limit within transaction
func (r *limitRepository) DeductLimit(tx *sqlx.Tx, customerID string, tenor int, amount float64) error {
	var columnName string
	switch tenor {
	case 1:
		columnName = "available_tenor_1"
	case 2:
		columnName = "available_tenor_2"
	case 3:
		columnName = "available_tenor_3"
	case 6:
		columnName = "available_tenor_6"
	default:
		return errors.New("invalid tenor")
	}

	query := `
		UPDATE credit_limits 
		SET ` + columnName + ` = ` + columnName + ` - $1,
		    updated_at = $2
		WHERE customer_id = $3 AND ` + columnName + ` >= $1
	`

	result, err := tx.Exec(query, amount, time.Now(), customerID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("insufficient credit limit")
	}

	return nil
}
