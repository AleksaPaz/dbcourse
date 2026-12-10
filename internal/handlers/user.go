package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"hotel.booking.natali/internal/domain"
	"hotel.booking.natali/internal/repository"
)

type userInput struct {
	Name    string `json:"name"`
	Surname string `json:"surname"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
}

type patchUserInput struct {
	Name    *string `json:"name"`
	Surname *string `json:"surname"`
	Phone   *string `json:"phone"`
	Email   *string `json:"email"`
}

func (app *Application) createUserHandler(w http.ResponseWriter, r *http.Request) {
	var input userInput
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, &err)
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Surname = strings.TrimSpace(input.Surname)
	input.Phone = strings.TrimSpace(input.Phone)
	input.Email = strings.TrimSpace(input.Email)
	if input.Name == "" || input.Surname == "" || input.Phone == "" || input.Email == "" {
		app.errorResponse(w, r, http.StatusBadRequest, "name, surname, phone and email are required")
		return
	}

	user, err := app.Repository.CreateUser(r.Context(), domain.User{
		Name: input.Name, Surname: input.Surname, Phone: input.Phone, Email: input.Email,
	})
	if err != nil {
		app.serverErrorResponse(w, r, fmt.Errorf("create user: %w", err))
		return
	}
	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/users/%s", user.ID))
	if err := app.writeJSON(w, http.StatusCreated, envelope{"user": user}, headers); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *Application) getUserHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}
	user, err := app.Repository.GetUserByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if err := app.writeJSON(w, http.StatusOK, envelope{"user": user}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *Application) listUsersHandler(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := app.readPagination(w, r)
	if !ok {
		return
	}
	users, err := app.Repository.ListUsers(r.Context(), limit, offset)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if err := app.writeJSON(w, http.StatusOK, envelope{"users": users}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *Application) updateUserHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}
	var input userInput
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, &err)
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Surname = strings.TrimSpace(input.Surname)
	input.Phone = strings.TrimSpace(input.Phone)
	input.Email = strings.TrimSpace(input.Email)
	if input.Name == "" || input.Surname == "" || input.Phone == "" || input.Email == "" {
		app.errorResponse(w, r, http.StatusBadRequest, "name, surname, phone and email are required")
		return
	}
	user, err := app.Repository.UpdateUser(r.Context(), domain.User{
		ID: id, Name: input.Name, Surname: input.Surname, Phone: input.Phone, Email: input.Email,
	})
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if err := app.writeJSON(w, http.StatusOK, envelope{"user": user}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *Application) patchUserHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}
	var input patchUserInput
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, &err)
		return
	}
	if input.Name == nil && input.Surname == nil && input.Phone == nil && input.Email == nil {
		app.errorResponse(w, r, http.StatusBadRequest, "at least one field must be provided")
		return
	}
	user, err := app.Repository.GetUserByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if input.Name != nil {
		user.Name = strings.TrimSpace(*input.Name)
	}
	if input.Surname != nil {
		user.Surname = strings.TrimSpace(*input.Surname)
	}
	if input.Phone != nil {
		user.Phone = strings.TrimSpace(*input.Phone)
	}
	if input.Email != nil {
		user.Email = strings.TrimSpace(*input.Email)
	}
	if user.Name == "" || user.Surname == "" || user.Phone == "" || user.Email == "" {
		app.errorResponse(w, r, http.StatusBadRequest, "user fields cannot be empty")
		return
	}
	user, err = app.Repository.UpdateUser(r.Context(), user)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if err := app.writeJSON(w, http.StatusOK, envelope{"user": user}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *Application) deleteUserHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := app.parseID(w, r)
	if !ok {
		return
	}
	err := app.Repository.DeleteUser(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		app.notFoundResponse(w, r)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if err := app.writeJSON(w, http.StatusOK, envelope{"message": "user deleted"}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// readPagination parses common limit/offset query parameters.
func (app *Application) readPagination(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	limit, offset := 20, 0
	var err error
	if value := r.URL.Query().Get("limit"); value != "" {
		limit, err = strconv.Atoi(value)
		if err != nil || limit < 1 || limit > 100 {
			app.errorResponse(w, r, http.StatusBadRequest, "limit must be between 1 and 100")
			return 0, 0, false
		}
	}
	if value := r.URL.Query().Get("offset"); value != "" {
		offset, err = strconv.Atoi(value)
		if err != nil || offset < 0 {
			app.errorResponse(w, r, http.StatusBadRequest, "offset must be zero or greater")
			return 0, 0, false
		}
	}
	return limit, offset, true
}
