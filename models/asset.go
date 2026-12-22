package models

import "time"

type Asset struct {
	ID           int64      `json:"id"`
	Code         string     `json:"code"`
	Name         string     `json:"name"`
	Category     *string    `json:"category"`
	AcquiredAt   *time.Time `json:"acquired_at"`
	AcquiredCost float64    `json:"acquired_cost" db:",default"`
	Status       string     `json:"status" db:",default"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
