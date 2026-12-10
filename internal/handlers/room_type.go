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

// roomTypeInput описывает входные данные для создания и обновления типа номера.
type roomTypeInput struct {
	Name        string  `json:"name"`
	Capacity    int16   `json:"capacity"`
	TotalRooms  int     `json:"total_rooms"`
	Description *string `json:"description"`
}

// createRoomTypeHandler создаёт новую категорию номеров для отеля.
func (app *Application) createRoomTypeHandler(w http.ResponseWriter, r *http.Request) {
	hotelID, err := uuid.Parse(chi.URLParam(r, "hotel_id"))
	if err != nil {
		app.errorResponse(w, r, http.StatusBadRequest, "hotel_id must be a valid UUID")
		return
	}

	var input roomTypeInput
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, &err)
		return
	}

	if input.Name == "" || input.Capacity < 1 || input.TotalRooms < 1 {
		app.errorResponse(w, r, http.StatusBadRequest,
			"name, capacity and total_rooms are required and must be positive")
		return
	}

	roomType, err := app.Repository.CreateRoomType(r.Context(), domain.RoomType{
		HotelID:     hotelID,
		Name:        input.Name,
		Capacity:    input.Capacity,
		TotalRooms:  input.TotalRooms,
		Description: input.Description,
	})
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/room-types/%s", roomType.ID))

	if err := app.writeJSON(w, http.StatusCreated, envelope{"room_type": roomType}, headers); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// getRoomTypeHandler возвращает категорию номеров по идентификатору.
func (app *Application) getRoomTypeHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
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

	if err := app.writeJSON(w, http.StatusOK, envelope{"room_type": roomType}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// listRoomTypesHandler возвращает категории номеров конкретного отеля.
func (app *Application) listRoomTypesHandler(w http.ResponseWriter, r *http.Request) {
	hotelID, err := uuid.Parse(chi.URLParam(r, "hotel_id"))
	if err != nil {
		app.errorResponse(w, r, http.StatusBadRequest, "hotel_id must be a valid UUID")
		return
	}

	roomTypes, err := app.Repository.ListRoomTypes(r.Context(), hotelID)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if err := app.writeJSON(w, http.StatusOK, envelope{"room_types": roomTypes}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// updateRoomTypeHandler обновляет информацию о категории номеров.
func (app *Application) updateRoomTypeHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}

	var input roomTypeInput
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, &err)
		return
	}

	if input.Name == "" || input.Capacity < 1 || input.TotalRooms < 1 {
		app.errorResponse(w, r, http.StatusBadRequest,
			"name, capacity and total_rooms are required and must be positive")
		return
	}

	roomType, err := app.Repository.UpdateRoomType(r.Context(), domain.RoomType{
		ID:          id,
		Name:        input.Name,
		Capacity:    input.Capacity,
		TotalRooms:  input.TotalRooms,
		Description: input.Description,
	})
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

// deleteRoomTypeHandler удаляет категорию номеров по идентификатору.
func (app *Application) deleteRoomTypeHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}

	if err := app.Repository.DeleteRoomType(r.Context(), id); errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
	} else if err != nil {
		app.serverErrorResponse(w, r, err)
	} else {
		if err := app.writeJSON(w, http.StatusOK, envelope{"message": "room type deleted"}, nil); err != nil {
			app.serverErrorResponse(w, r, err)
		}
	}
}
