package handlers

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"hotel.booking.natali/internal/domain"
	"hotel.booking.natali/internal/repository"
)

type patchHotelInput struct {
	Name        *string  `json:"name"`
	City        *string  `json:"city"`
	Address     *string  `json:"address"`
	Description *string  `json:"description"`
	Rating      *float64 `json:"rating"`
}

func (app *Application) patchHotelHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}
	var input patchHotelInput
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, &err)
		return
	}
	if input.Name == nil && input.City == nil && input.Address == nil && input.Description == nil && input.Rating == nil {
		app.errorResponse(w, r, http.StatusBadRequest, "at least one field must be provided")
		return
	}
	hotel, err := app.Repository.GetHotelByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if input.Name != nil {
		hotel.Name = *input.Name
	}
	if input.City != nil {
		hotel.City = *input.City
	}
	if input.Address != nil {
		hotel.Address = *input.Address
	}
	if input.Description != nil {
		hotel.Description = input.Description
	}
	if input.Rating != nil {
		hotel.Rating = *input.Rating
	}
	if hotel.Name == "" || hotel.City == "" || hotel.Address == "" {
		app.errorResponse(w, r, http.StatusBadRequest, "name, city and address cannot be empty")
		return
	}
	if hotel.Rating < 0 || hotel.Rating > 5 {
		app.errorResponse(w, r, http.StatusBadRequest, "rating must be between 0 and 5")
		return
	}
	hotel, err = app.Repository.UpdateHotel(r.Context(), hotel)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if err := app.writeJSON(w, http.StatusOK, envelope{"hotel": hotel}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

type patchRoomTypeInput struct {
	Name        *string `json:"name"`
	Capacity    *int16  `json:"capacity"`
	TotalRooms  *int    `json:"total_rooms"`
	Description *string `json:"description"`
}

func (app *Application) patchRoomTypeHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}
	var input patchRoomTypeInput
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, &err)
		return
	}
	if input.Name == nil && input.Capacity == nil && input.TotalRooms == nil && input.Description == nil {
		app.errorResponse(w, r, http.StatusBadRequest, "at least one field must be provided")
		return
	}
	roomType, err := app.Repository.GetRoomTypeByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if input.Name != nil {
		roomType.Name = *input.Name
	}
	if input.Capacity != nil {
		roomType.Capacity = *input.Capacity
	}
	if input.TotalRooms != nil {
		roomType.TotalRooms = *input.TotalRooms
	}
	if input.Description != nil {
		roomType.Description = input.Description
	}
	if roomType.Name == "" || roomType.Capacity <= 0 || roomType.TotalRooms <= 0 {
		app.errorResponse(w, r, http.StatusBadRequest, "name, capacity and total_rooms must be positive")
		return
	}
	roomType, err = app.Repository.UpdateRoomType(r.Context(), roomType)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if err := app.writeJSON(w, http.StatusOK, envelope{"room_type": roomType}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

type patchInventoryInput struct {
	StayDate       *domain.Date `json:"stay_date"`
	Price          *float64     `json:"price"`
	AvailableRooms *int         `json:"available_rooms"`
}

func (app *Application) patchRoomInventoryHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}
	var input patchInventoryInput
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, &err)
		return
	}
	if input.StayDate == nil && input.Price == nil && input.AvailableRooms == nil {
		app.errorResponse(w, r, http.StatusBadRequest, "at least one field must be provided")
		return
	}
	inventory, err := app.Repository.GetRoomInventoryByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if input.StayDate != nil {
		if input.StayDate.Time().IsZero() {
			app.errorResponse(w, r, http.StatusBadRequest, "stay_date must be a valid date")
			return
		}
		inventory.StayDate = *input.StayDate
	}
	if input.Price != nil {
		inventory.Price = *input.Price
	}
	if input.AvailableRooms != nil {
		inventory.AvailableRooms = *input.AvailableRooms
	}
	if inventory.Price < 0 || inventory.AvailableRooms < 0 {
		app.errorResponse(w, r, http.StatusBadRequest, "price and available_rooms cannot be negative")
		return
	}
	inventory, err = app.Repository.UpdateRoomInventory(r.Context(), inventory)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if err := app.writeJSON(w, http.StatusOK, envelope{"room_inventory": inventory}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// parseRouteUUID parses a named UUID parameter used by nested resources.
func (app *Application) parseRouteUUID(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	if err != nil {
		app.errorResponse(w, r, http.StatusBadRequest, name+" must be a valid UUID")
		return uuid.Nil, false
	}
	return id, true
}
