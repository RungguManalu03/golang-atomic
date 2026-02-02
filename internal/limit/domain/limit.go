package domain

import "time"

type CreditLimit struct {
	ID              string    `db:"id" json:"id"`
	CustomerID      string    `db:"customer_id" json:"customer_id"`
	Tenor1Month     float64   `db:"tenor_1_month" json:"tenor_1_month"`
	Tenor2Month     float64   `db:"tenor_2_month" json:"tenor_2_month"`
	Tenor3Month     float64   `db:"tenor_3_month" json:"tenor_3_month"`
	Tenor6Month     float64   `db:"tenor_6_month" json:"tenor_6_month"`
	AvailableTenor1 float64   `db:"available_tenor_1" json:"available_tenor_1"`
	AvailableTenor2 float64   `db:"available_tenor_2" json:"available_tenor_2"`
	AvailableTenor3 float64   `db:"available_tenor_3" json:"available_tenor_3"`
	AvailableTenor6 float64   `db:"available_tenor_6" json:"available_tenor_6"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
}

type CreditLimitResponse struct {
	CustomerID      string    `json:"customer_id"`
	Tenor1Month     float64   `json:"tenor_1_month"`
	Tenor2Month     float64   `json:"tenor_2_month"`
	Tenor3Month     float64   `json:"tenor_3_month"`
	Tenor6Month     float64   `json:"tenor_6_month"`
	AvailableTenor1 float64   `json:"available_tenor_1"`
	AvailableTenor2 float64   `json:"available_tenor_2"`
	AvailableTenor3 float64   `json:"available_tenor_3"`
	AvailableTenor6 float64   `json:"available_tenor_6"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type AvailableLimitResponse struct {
	Tenor          int     `json:"tenor"`
	TotalLimit     float64 `json:"total_limit"`
	AvailableLimit float64 `json:"available_limit"`
	UsedLimit      float64 `json:"used_limit"`
}
