package domain

import "time"

type Transaction struct {
	ID                string    `db:"id" json:"id"`
	CustomerID        string    `db:"customer_id" json:"customer_id"`
	ContractNumber    string    `db:"contract_number" json:"contract_number"`
	AssetName         string    `db:"asset_name" json:"asset_name"`
	OTR               float64   `db:"otr" json:"otr"`
	AdminFee          float64   `db:"admin_fee" json:"admin_fee"`
	InstallmentAmount float64   `db:"installment_amount" json:"installment_amount"`
	InterestAmount    float64   `db:"interest_amount" json:"interest_amount"`
	Tenor             int       `db:"tenor" json:"tenor"`
	Status            string    `db:"status" json:"status"`
	CreatedAt         time.Time `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time `db:"updated_at" json:"updated_at"`
}

type CreateTransactionRequest struct {
	AssetName         string  `json:"asset_name" binding:"required"`
	OTR               float64 `json:"otr" binding:"required,min=1"`
	AdminFee          float64 `json:"admin_fee" binding:"required,min=0"`
	InstallmentAmount float64 `json:"installment_amount" binding:"required,min=1"`
	InterestAmount    float64 `json:"interest_amount" binding:"required,min=0"`
	Tenor             int     `json:"tenor" binding:"required,oneof=1 2 3 6"`
}

type TransactionResponse struct {
	ID                string    `json:"id"`
	CustomerID        string    `json:"customer_id"`
	ContractNumber    string    `json:"contract_number"`
	AssetName         string    `json:"asset_name"`
	OTR               float64   `json:"otr"`
	AdminFee          float64   `json:"admin_fee"`
	InstallmentAmount float64   `json:"installment_amount"`
	InterestAmount    float64   `json:"interest_amount"`
	Tenor             int       `json:"tenor"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
}

type TransactionListResponse struct {
	Transactions []TransactionResponse `json:"transactions"`
	Total        int                   `json:"total"`
}

const (
	TransactionStatusPending   = "PENDING"
	TransactionStatusApproved  = "APPROVED"
	TransactionStatusRejected  = "REJECTED"
	TransactionStatusCompleted = "COMPLETED"
)
