package models

import "time"

type Journal struct {
	ID          int64      `json:"id"`
	Number      string     `json:"number"`
	Status      string     `json:"status" db:",default"`
	Period      string     `json:"period"`
	Description *string    `json:"description"`
	PostedAt    *time.Time `json:"posted_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
