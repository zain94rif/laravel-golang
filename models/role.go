package models

import "time"

type Role struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	IsSystem  bool      `json:"is_system" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Users       []User       `json:"users,omitzero" model:"belongs_to_many"`
	Permissions []Permission `json:"permissions,omitzero" model:"belongs_to_many"`
}

type Permission struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Key       string    `json:"key"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Roles []Role `json:"roles,omitzero" model:"belongs_to_many"`
}
