package domain

import "github.com/google/uuid"

// Hotel описывает отель, доступный для бронирования.
type Hotel struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	City        string    `json:"city" db:"city"`
	Address     string    `json:"address" db:"address"`
	Description *string   `json:"description,omitempty" db:"description"`
	Rating      float64   `json:"rating" db:"rating"`
}
