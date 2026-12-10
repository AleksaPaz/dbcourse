package domain

import "github.com/google/uuid"

// User описывает пользователя системы бронирования.
type User struct {
	ID      uuid.UUID `json:"id" db:"id"`
	Name    string    `json:"name" db:"name"`
	Surname string    `json:"surname" db:"surname"`
	Phone   string    `json:"phone" db:"phone"`
	Email   string    `json:"email" db:"email"`
}
