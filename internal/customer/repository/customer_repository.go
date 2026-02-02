package repository

import (
	"database/sql"
	"errors"
	"pt-xyz/internal/customer/domain"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type CustomerRepository interface {
	Create(customer *domain.Customer) error
	GetByID(id string) (*domain.Customer, error)
	GetByNIK(nik string) (*domain.Customer, error)
	GetByEmail(email string) (*domain.Customer, error)
	Update(customer *domain.Customer) error
	Delete(id string) error
}

type customerRepository struct {
	db *sqlx.DB
}

func NewCustomerRepository(db *sqlx.DB) CustomerRepository {
	return &customerRepository{db: db}
}

func (r *customerRepository) Create(customer *domain.Customer) error {
	customer.ID = uuid.New().String()
	customer.CreatedAt = time.Now()
	customer.UpdatedAt = time.Now()
	customer.IsActive = true

	query := `
		INSERT INTO customers (
			id, nik, full_name, legal_name, birth_place, birth_date,
			salary, ktp_photo, selfie_photo, password_hash, email,
			phone_number, is_active, created_at, updated_at
		) VALUES (
			:id, :nik, :full_name, :legal_name, :birth_place, :birth_date,
			:salary, :ktp_photo, :selfie_photo, :password_hash, :email,
			:phone_number, :is_active, :created_at, :updated_at
		)
	`

	_, err := r.db.NamedExec(query, customer)
	return err
}

func (r *customerRepository) GetByID(id string) (*domain.Customer, error) {
	var customer domain.Customer
	query := `SELECT * FROM customers WHERE id = $1 AND is_active = true`

	err := r.db.Get(&customer, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("customer not found")
		}
		return nil, err
	}

	return &customer, nil
}

func (r *customerRepository) GetByNIK(nik string) (*domain.Customer, error) {
	var customer domain.Customer
	query := `SELECT * FROM customers WHERE nik = $1`

	err := r.db.Get(&customer, query, nik)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("customer not found")
		}
		return nil, err
	}

	return &customer, nil
}

func (r *customerRepository) GetByEmail(email string) (*domain.Customer, error) {
	var customer domain.Customer
	query := `SELECT * FROM customers WHERE email = $1`

	err := r.db.Get(&customer, query, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("customer not found")
		}
		return nil, err
	}

	return &customer, nil
}

func (r *customerRepository) Update(customer *domain.Customer) error {
	customer.UpdatedAt = time.Now()

	query := `
		UPDATE customers SET
			full_name = :full_name,
			email = :email,
			phone_number = :phone_number,
			salary = :salary,
			updated_at = :updated_at
		WHERE id = :id
	`

	result, err := r.db.NamedExec(query, customer)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("customer not found")
	}

	return nil
}

func (r *customerRepository) Delete(id string) error {
	query := `UPDATE customers SET is_active = false, updated_at = $1 WHERE id = $2`
	result, err := r.db.Exec(query, time.Now(), id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("customer not found")
	}

	return nil
}
