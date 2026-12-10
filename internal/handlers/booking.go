package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"hotel.booking.natali/internal/domain"
	"hotel.booking.natali/internal/repository"
)

// createBookingInput описывает входные данные для создания бронирования.
type createBookingInput struct {
	UserID   uuid.UUID                `json:"user_id"`
	HotelID  uuid.UUID                `json:"hotel_id"`
	CheckIn  domain.Date              `json:"check_in"`
	CheckOut domain.Date              `json:"check_out"`
	Items    []createBookingItemInput `json:"items"`
}

// createBookingItemInput описывает тип номера и количество комнат.
type createBookingItemInput struct {
	RoomTypeID uuid.UUID `json:"room_type_id"`
	RoomsCount int       `json:"rooms_count"`
}

// createBookingHandler создаёт новое бронирование.
func (app *Application) createBookingHandler(w http.ResponseWriter, r *http.Request) {
	var input createBookingInput

	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, &err)
		return
	}

	// Проверяем обязательные идентификаторы.
	if input.UserID == uuid.Nil {
		app.errorResponse(w, r, http.StatusBadRequest, "user_id is required")
		return
	}

	if input.HotelID == uuid.Nil {
		app.errorResponse(w, r, http.StatusBadRequest, "hotel_id is required")
		return
	}

	// Проверяем даты проживания.
	if input.CheckIn.Time().IsZero() || input.CheckOut.Time().IsZero() ||
		!input.CheckOut.Time().After(input.CheckIn.Time()) {
		app.errorResponse(w, r, http.StatusBadRequest, "check_in and check_out are required, and check_out must be after check_in")
		return
	}

	if len(input.Items) == 0 {
		app.errorResponse(w, r, http.StatusBadRequest, "at least one room type is required")
		return
	}

	// Преобразуем входные позиции в доменные модели.
	items := make([]domain.BookingItem, 0, len(input.Items))

	for _, item := range input.Items {
		if item.RoomTypeID == uuid.Nil {
			app.errorResponse(w, r, http.StatusBadRequest, "room_type_id is required")
			return
		}

		if item.RoomsCount <= 0 {
			app.errorResponse(w, r, http.StatusBadRequest, "rooms_count must be greater than zero")
			return
		}

		items = append(items, domain.BookingItem{
			RoomTypeID: item.RoomTypeID,
			RoomsCount: item.RoomsCount,
		})
	}

	// Репозиторий самостоятельно рассчитывает стоимость и назначает статус.
	booking, createdItems, err := app.Repository.CreateBooking(
		r.Context(),
		domain.Booking{
			UserID:   input.UserID,
			HotelID:  input.HotelID,
			CheckIn:  input.CheckIn,
			CheckOut: input.CheckOut,
		},
		items,
	)

	switch {
	case errors.Is(err, repository.ErrInvalidBooking):
		app.errorResponse(w, r, http.StatusBadRequest, "Invalid booking data")
		return

	case errors.Is(err, repository.ErrInsufficientInventory):
		app.logError(err)
		app.errorResponse(w, r, http.StatusConflict, "Insufficient room inventory")
		return

	case errors.Is(err, repository.ErrNotFound):
		app.notFoundResponse(w, r)
		return

	case err != nil:
		app.serverErrorResponse(w, r, fmt.Errorf("create booking: %w", err))
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/bookings/%s", booking.ID))

	if err := app.writeJSON(w, http.StatusCreated, envelope{
		"booking": booking,
		"items":   createdItems,
	}, headers); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// getBookingHandler returns booking details together with its booking items.
func (app *Application) getBookingHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}
	booking, items, err := app.Repository.GetBookingByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if err := app.writeJSON(w, http.StatusOK, envelope{"booking": booking, "items": items}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// listUserBookingsHandler returns a user's bookings. Booking items are available from the detail route.
func (app *Application) listUserBookingsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := app.parseRouteUUID(w, r, "user_id")
	if !ok {
		return
	}
	if _, err := app.Repository.GetUserByID(r.Context(), userID); errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	} else if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	bookings, err := app.Repository.ListBookingsByUserID(r.Context(), userID)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if err := app.writeJSON(w, http.StatusOK, envelope{"bookings": bookings}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

type cancelBookingInput struct {
	UserID uuid.UUID `json:"user_id"`
}

// cancelBookingHandler cancels a confirmed booking belonging to the supplied user.
func (app *Application) cancelBookingHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}
	var input cancelBookingInput
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, &err)
		return
	}
	if input.UserID == uuid.Nil {
		app.errorResponse(w, r, http.StatusBadRequest, "user_id is required")
		return
	}
	err := app.Repository.CancelBooking(r.Context(), id, input.UserID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		app.notFoundResponse(w, r)
	case errors.Is(err, repository.ErrInvalidBooking):
		app.errorResponse(w, r, http.StatusBadRequest, "booking cannot be cancelled")
	case err != nil:
		app.serverErrorResponse(w, r, err)
	default:
		if err := app.writeJSON(w, http.StatusOK, envelope{"message": "booking cancelled"}, nil); err != nil {
			app.serverErrorResponse(w, r, err)
		}
	}
}
