package domain

import "github.com/google/uuid"

// Booking описывает бронирование пользователя в выбранном отеле.
type Booking struct {
	ID         uuid.UUID     `json:"id" db:"id"`
	UserID     uuid.UUID     `json:"user_id" db:"user_id"`
	HotelID    uuid.UUID     `json:"hotel_id" db:"hotel_id"`
	CheckIn    Date          `json:"check_in" db:"check_in"`
	CheckOut   Date          `json:"check_out" db:"check_out"`
	Status     BookingStatus `json:"status" db:"status"`
	TotalPrice float64       `json:"total_price" db:"total_price"`
	CreatedAt  Time          `json:"created_at" db:"created_at"`
}
