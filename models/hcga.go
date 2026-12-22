package models

import "time"

type Employee struct {
	ID        int64      `json:"id"`
	Code      string     `json:"code"`
	Name      string     `json:"name"`
	Email     *string    `json:"email"`
	Title     *string    `json:"title"`
	Status    string     `json:"status" db:",default"`
	HiredAt   *time.Time `json:"hired_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type LeaveRequest struct {
	ID         int64      `json:"id"`
	Number     string     `json:"number"`
	EmployeeID int64      `json:"employee_id"`
	Type       string     `json:"type"`
	Status     string     `json:"status" db:",default"`
	StartDate  *time.Time `json:"start_date"`
	EndDate    *time.Time `json:"end_date"`
	Reason     *string    `json:"reason"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Employee *Employee `json:"employee,omitzero" model:"belongs_to"`
}
