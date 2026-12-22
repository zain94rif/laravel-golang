package models

import "time"

type ProjectTask struct {
	ID        int64      `json:"id"`
	Project   string     `json:"project"`
	Name      string     `json:"name"`
	Status    string     `json:"status" db:",default"`
	Weight    float64    `json:"weight" db:",default"`
	DueDate   *time.Time `json:"due_date"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type Bast struct {
	ID         int64      `json:"id"`
	Number     string     `json:"number"`
	Project    string     `json:"project"`
	Status     string     `json:"status" db:",default"`
	ApprovedAt *time.Time `json:"approved_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
