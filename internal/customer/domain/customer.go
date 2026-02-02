package domain

import (
	"time"
)

type Customer struct {
	ID           string    `db:"id" json:"id"`
	NIK          string    `db:"nik" json:"nik"`
	FullName     string    `db:"full_name" json:"full_name"`
	LegalName    string    `db:"legal_name" json:"legal_name"`
	BirthPlace   string    `db:"birth_place" json:"birth_place"`
	BirthDate    time.Time `db:"birth_date" json:"birth_date"`
	Salary       float64   `db:"salary" json:"salary"`
	KTPPhoto     string    `db:"ktp_photo" json:"ktp_photo"`
	SelfiePhoto  string    `db:"selfie_photo" json:"selfie_photo"`
	PasswordHash string    `db:"password_hash" json:"-"`
	Email        string    `db:"email" json:"email"`
	PhoneNumber  string    `db:"phone_number" json:"phone_number"`
	IsActive     bool      `db:"is_active" json:"is_active"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

type CreateCustomerRequest struct {
	NIK         string  `json:"nik" binding:"required"`
	FullName    string  `json:"full_name" binding:"required"`
	LegalName   string  `json:"legal_name" binding:"required"`
	BirthPlace  string  `json:"birth_place" binding:"required"`
	BirthDate   string  `json:"birth_date" binding:"required"`
	Salary      float64 `json:"salary" binding:"required,min=0"`
	KTPPhoto    string  `json:"ktp_photo" binding:"required"`
	SelfiePhoto string  `json:"selfie_photo" binding:"required"`
	Email       string  `json:"email" binding:"required,email"`
	PhoneNumber string  `json:"phone_number" binding:"required"`
	Password    string  `json:"password" binding:"required,min=8"`
}

type UpdateCustomerRequest struct {
	FullName    string  `json:"full_name"`
	Email       string  `json:"email" binding:"omitempty,email"`
	PhoneNumber string  `json:"phone_number"`
	Salary      float64 `json:"salary" binding:"omitempty,min=0"`
}

type CustomerResponse struct {
	ID          string    `json:"id"`
	NIK         string    `json:"nik"`
	FullName    string    `json:"full_name"`
	LegalName   string    `json:"legal_name"`
	BirthPlace  string    `json:"birth_place"`
	BirthDate   time.Time `json:"birth_date"`
	Salary      float64   `json:"salary"`
	Email       string    `json:"email"`
	PhoneNumber string    `json:"phone_number"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}
