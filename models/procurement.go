package models

import "time"

type PurchaseRequest struct {
	ID          int64     `json:"id"`
	Number      string    `json:"number"`
	RequesterID *int64    `json:"requester_id"`
	Status      string    `json:"status" db:",default"`
	Notes       *string   `json:"notes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PurchaseOrder struct {
	ID                int64     `json:"id"`
	Number            string    `json:"number"`
	SupplierID        int64     `json:"supplier_id"`
	PurchaseRequestID *int64    `json:"purchase_request_id"`
	Status            string    `json:"status" db:",default"`
	Total             float64   `json:"total" db:",default"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	Supplier        *Supplier        `json:"supplier,omitzero" model:"belongs_to"`
	PurchaseRequest *PurchaseRequest `json:"purchase_request,omitzero" model:"belongs_to"`
}
