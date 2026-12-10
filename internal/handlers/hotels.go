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

type hotelInput struct {
	Name        string   `json:"name"`
	City        string   `json:"city"`
	Address     string   `json:"address"`
	Description *string  `json:"description"`
	Rating      *float64 `json:"rating"`
}

// createHotelHandler создаёт отель.
func (app *Application) createHotelHandler(w http.ResponseWriter, r *http.Request) {
	var input hotelInput
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, &err)
		return
	}
	if input.Name == "" || input.City == "" || input.Address == "" {
		app.errorResponse(w, r, http.StatusBadRequest, "name, city and address are required")
		return
	}
	rating := 0.0
	if input.Rating != nil {
		rating = *input.Rating
	}
	if rating < 0 || rating > 5 {
		app.errorResponse(w, r, http.StatusBadRequest, "rating must be between 0 and 5")
		return
	}

	hotel, err := app.Repository.CreateHotel(r.Context(), domain.Hotel{
		Name: input.Name, City: input.City, Address: input.Address,
		Description: input.Description, Rating: rating,
	})
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/hotels/%s", hotel.ID))
	if err := app.writeJSON(w, http.StatusCreated, envelope{"hotel": hotel}, headers); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// getHotelHandler возвращает отель по идентификатору.
func (app *Application) getHotelHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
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
	if err := app.writeJSON(w, http.StatusOK, envelope{"hotel": hotel}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// listHotelsHandler возвращает список отелей с фильтрацией и пагинацией.
func (app *Application) listHotelsHandler(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := app.readPagination(w, r)
	if !ok {
		return
	}
	hotels, err := app.Repository.ListHotels(r.Context(), r.URL.Query().Get("city"), limit, offset)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if err := app.writeJSON(w, http.StatusOK, envelope{"hotels": hotels}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// updateHotelHandler обновляет данные отеля.
func (app *Application) updateHotelHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}
	var input hotelInput
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, &err)
		return
	}
	if input.Name == "" || input.City == "" || input.Address == "" {
		app.errorResponse(w, r, http.StatusBadRequest, "name, city and address are required")
		return
	}
	// Rating may be omitted from PUT; in that case preserve the current value.
	current, err := app.Repository.GetHotelByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	rating := current.Rating
	if input.Rating != nil {
		rating = *input.Rating
	}
	if rating < 0 || rating > 5 {
		app.errorResponse(w, r, http.StatusBadRequest, "rating must be between 0 and 5")
		return
	}
	hotel, err := app.Repository.UpdateHotel(r.Context(), domain.Hotel{
		ID: id, Name: input.Name, City: input.City, Address: input.Address,
		Description: input.Description, Rating: rating,
	})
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

// deleteHotelHandler удаляет отель по идентификатору.
func (app *Application) deleteHotelHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}
	if err := app.Repository.DeleteHotel(r.Context(), id); errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
	} else if err != nil {
		app.serverErrorResponse(w, r, err)
	} else {
		if err := app.writeJSON(w, http.StatusOK, envelope{"message": "hotel deleted"}, nil); err != nil {
			app.serverErrorResponse(w, r, err)
		}
	}
}

// parseID извлекает и проверяет UUID из URL.
func (app *Application) parseID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		app.errorResponse(w, r, http.StatusBadRequest, "id must be a valid UUID")
		return uuid.Nil, false
	}
	return id, true
}
