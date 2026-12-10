package domain

import "github.com/google/uuid"

// RoomType описывает категорию номеров конкретного отеля.
type RoomType struct {
	ID          uuid.UUID `json:"id" db:"id"`
	HotelID     uuid.UUID `json:"hotel_id" db:"hotel_id"`
	Name        string    `json:"name" db:"name"`
	Capacity    int16     `json:"capacity" db:"capacity"`
	TotalRooms  int       `json:"total_rooms" db:"total_rooms"`
	Description *string   `json:"description,omitempty" db:"description"`
}
