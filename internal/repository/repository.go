package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"hotel.booking.natali/internal/domain"
)

// ErrNotFound возвращается, если запрошенная запись не найдена.
var ErrNotFound = errors.New("record not found")

// ErrInvalidBooking возвращается при некорректных данных бронирования.
var ErrInvalidBooking = errors.New("invalid booking")

// ErrInsufficientInventory возвращается, если номеров недостаточно.
var ErrInsufficientInventory = errors.New("insufficient room inventory")

// Repository описывает операции приложения с базой данных.
type Repository interface {
	// Users
	CreateUser(ctx context.Context, user domain.User) (domain.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error)
	ListUsers(ctx context.Context, limit, offset int) ([]domain.User, error)
	UpdateUser(ctx context.Context, user domain.User) (domain.User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error

	// Hotels
	CreateHotel(ctx context.Context, hotel domain.Hotel) (domain.Hotel, error)
	GetHotelByID(ctx context.Context, id uuid.UUID) (domain.Hotel, error)
	ListHotels(ctx context.Context, city string, limit, offset int) ([]domain.Hotel, error)
	UpdateHotel(ctx context.Context, hotel domain.Hotel) (domain.Hotel, error)
	DeleteHotel(ctx context.Context, id uuid.UUID) error

	// Room types
	CreateRoomType(ctx context.Context, roomType domain.RoomType) (domain.RoomType, error)
	GetRoomTypeByID(ctx context.Context, id uuid.UUID) (domain.RoomType, error)
	ListRoomTypes(ctx context.Context, hotelID uuid.UUID) ([]domain.RoomType, error)
	UpdateRoomType(ctx context.Context, roomType domain.RoomType) (domain.RoomType, error)
	DeleteRoomType(ctx context.Context, id uuid.UUID) error

	//Room-inventory
	CreateRoomInventory(ctx context.Context, inventory domain.RoomInventory) (domain.RoomInventory, error)
	GetRoomInventoryByID(ctx context.Context, id uuid.UUID) (domain.RoomInventory, error)
	ListRoomInventory(ctx context.Context, roomTypeID uuid.UUID) ([]domain.RoomInventory, error)
	UpdateRoomInventory(ctx context.Context, inventory domain.RoomInventory) (domain.RoomInventory, error)
	DeleteRoomInventory(ctx context.Context, id uuid.UUID) error

	// Bookings
	CreateBooking(ctx context.Context, booking domain.Booking, items []domain.BookingItem) (domain.Booking, []domain.BookingItem, error)
	GetBookingByID(ctx context.Context, id uuid.UUID) (domain.Booking, []domain.BookingItem, error)
	ListBookingsByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error)
	CancelBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) error
}
