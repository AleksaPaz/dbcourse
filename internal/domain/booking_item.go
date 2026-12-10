package domain

import "github.com/google/uuid"

// BookingItem описывает один тип номера в составе бронирования.
type BookingItem struct {
	ID         uuid.UUID `json:"id" db:"id"`
	BookingID  uuid.UUID `json:"booking_id" db:"booking_id"`
	RoomTypeID uuid.UUID `json:"room_type_id" db:"room_type_id"`
	RoomsCount int       `json:"rooms_count" db:"rooms_count"`
}
