package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"hotel.booking.natali/internal/domain"
	"hotel.booking.natali/internal/repository"
)

// roomInventoryInput описывает входные данные для создания и обновления доступности.
type roomInventoryInput struct {
	StayDate       domain.Date `json:"stay_date"`
	Price          float64     `json:"price"`
	AvailableRooms int         `json:"available_rooms"`
}

// createRoomInventoryHandler создаёт запись доступности для типа номера.
func (app *Application) createRoomInventoryHandler(w http.ResponseWriter, r *http.Request) {
	roomTypeID, err := uuid.Parse(chi.URLParam(r, "room_type_id"))
	if err != nil {
		app.errorResponse(w, r, http.StatusBadRequest, "room_type_id must be a valid UUID")
		return
	}

	// Получаем тип номера, чтобы взять правильный hotel_id.
	roomType, err := app.Repository.GetRoomTypeByID(r.Context(), roomTypeID)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	var input roomInventoryInput
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, &err)
		return
	}

	if input.StayDate.Time().IsZero() {
		app.errorResponse(w, r, http.StatusBadRequest, "stay_date is required")
		return
	}

	if input.Price < 0 {
		app.errorResponse(w, r, http.StatusBadRequest, "price cannot be negative")
		return
	}

	if input.AvailableRooms < 0 {
		app.errorResponse(w, r, http.StatusBadRequest, "available_rooms cannot be negative")
		return
	}

	inventory, err := app.Repository.CreateRoomInventory(r.Context(), domain.RoomInventory{
		RoomTypeID:     roomType.ID,
		HotelID:        roomType.HotelID,
		StayDate:       input.StayDate,
		Price:          input.Price,
		AvailableRooms: input.AvailableRooms,
	})
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/room-inventory/%s", inventory.ID))

	if err := app.writeJSON(w, http.StatusCreated, envelope{
		"room_inventory": inventory,
	}, headers); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// listRoomInventoryHandler возвращает календарь доступности типа номера.
func (app *Application) listRoomInventoryHandler(w http.ResponseWriter, r *http.Request) {
	roomTypeID, err := uuid.Parse(chi.URLParam(r, "room_type_id"))
	if err != nil {
		app.errorResponse(w, r, http.StatusBadRequest, "room_type_id must be a valid UUID")
		return
	}

	// Проверяем, что тип номера существует.
	_, err = app.Repository.GetRoomTypeByID(r.Context(), roomTypeID)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	inventory, err := app.Repository.ListRoomInventory(r.Context(), roomTypeID)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if err := app.writeJSON(w, http.StatusOK, envelope{
		"room_inventory": inventory,
	}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// getRoomInventoryHandler возвращает запись доступности по идентификатору.
func (app *Application) getRoomInventoryHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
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

	if err := app.writeJSON(w, http.StatusOK, envelope{
		"room_inventory": inventory,
	}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// updateRoomInventoryHandler обновляет дату, цену и количество доступных номеров.
func (app *Application) updateRoomInventoryHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}

	var input roomInventoryInput
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, &err)
		return
	}

	if input.StayDate.Time().IsZero() {
		app.errorResponse(w, r, http.StatusBadRequest, "stay_date is required")
		return
	}

	if input.Price < 0 {
		app.errorResponse(w, r, http.StatusBadRequest, "price cannot be negative")
		return
	}

	if input.AvailableRooms < 0 {
		app.errorResponse(w, r, http.StatusBadRequest, "available_rooms cannot be negative")
		return
	}

	// Получаем существующую запись, чтобы сохранить её связи с отелем и типом номера.
	inventory, err := app.Repository.GetRoomInventoryByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	inventory.StayDate = input.StayDate
	inventory.Price = input.Price
	inventory.AvailableRooms = input.AvailableRooms

	inventory, err = app.Repository.UpdateRoomInventory(r.Context(), inventory)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if err := app.writeJSON(w, http.StatusOK, envelope{
		"room_inventory": inventory,
	}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// deleteRoomInventoryHandler удаляет запись доступности по идентификатору.
func (app *Application) deleteRoomInventoryHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}

	err := app.Repository.DeleteRoomInventory(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if err := app.writeJSON(w, http.StatusOK, envelope{
		"message": "room inventory deleted",
	}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
