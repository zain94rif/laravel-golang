package models

import "time"

type StockMovement struct {
	ID        int64      `json:"id"`
	Number    string     `json:"number"`
	ItemID    int64      `json:"item_id"`
	Warehouse string     `json:"warehouse"`
	Movement  string     `json:"movement"`
	Quantity  float64    `json:"quantity"`
	Reference *string    `json:"reference"`
	PostedAt  *time.Time `json:"posted_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Item *Item `json:"item,omitzero" model:"belongs_to"`
}
