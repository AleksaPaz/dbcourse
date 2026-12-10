package domain

import (
	"github.com/google/uuid"
)

// RoomInventory описывает доступность и стоимость типа номера на конкретную дату.
type RoomInventory struct {
	ID             uuid.UUID `json:"id" db:"id"`
	RoomTypeID     uuid.UUID `json:"room_type_id" db:"room_type_id"`
	HotelID        uuid.UUID `json:"hotel_id" db:"hotel_id"`
	StayDate       Date      `json:"stay_date" db:"stay_date"`
	Price          float64   `json:"price" db:"price"`
	AvailableRooms int       `json:"available_rooms" db:"available_rooms"`
}
