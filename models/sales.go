package models

import "time"

type Quotation struct {
	ID         int64      `json:"id"`
	Number     string     `json:"number"`
	CustomerID int64      `json:"customer_id"`
	Status     string     `json:"status" db:",default"`
	Total      float64    `json:"total" db:",default"`
	IssuedAt   *time.Time `json:"issued_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Customer *Customer `json:"customer,omitzero" model:"belongs_to"`
}

type Contract struct {
	ID          int64      `json:"id"`
	Number      string     `json:"number"`
	QuotationID *int64     `json:"quotation_id"`
	CustomerID  int64      `json:"customer_id"`
	Status      string     `json:"status" db:",default"`
	Total       float64    `json:"total" db:",default"`
	SignedAt    *time.Time `json:"signed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Customer  *Customer  `json:"customer,omitzero" model:"belongs_to"`
	Quotation *Quotation `json:"quotation,omitzero" model:"belongs_to"`
}
