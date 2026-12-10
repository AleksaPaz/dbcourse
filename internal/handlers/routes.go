package handlers

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Routes регистрирует HTTP-маршруты приложения.
func (app *Application) Routes() *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	// Health check
	r.Get("/v1/healthcheck", app.healthcheckHandler)

	// Users
	r.Post("/v1/users", app.createUserHandler)
	r.Get("/v1/users", app.listUsersHandler)
	r.Get("/v1/users/{id}", app.getUserHandler)
	r.Put("/v1/users/{id}", app.updateUserHandler)
	r.Patch("/v1/users/{id}", app.patchUserHandler)
	r.Delete("/v1/users/{id}", app.deleteUserHandler)
	r.Get("/v1/users/{user_id}/bookings", app.listUserBookingsHandler)

	// Hotels
	r.Post("/v1/hotels", app.createHotelHandler)
	r.Get("/v1/hotels", app.listHotelsHandler)
	r.Get("/v1/hotels/{id}", app.getHotelHandler)
	r.Put("/v1/hotels/{id}", app.updateHotelHandler)
	r.Patch("/v1/hotels/{id}", app.patchHotelHandler)
	r.Delete("/v1/hotels/{id}", app.deleteHotelHandler)

	// Room types
	r.Post("/v1/hotels/{hotel_id}/room-types", app.createRoomTypeHandler)
	r.Get("/v1/hotels/{hotel_id}/room-types", app.listRoomTypesHandler)
	r.Get("/v1/room-types/{id}", app.getRoomTypeHandler)
	r.Put("/v1/room-types/{id}", app.updateRoomTypeHandler)
	r.Patch("/v1/room-types/{id}", app.patchRoomTypeHandler)
	r.Delete("/v1/room-types/{id}", app.deleteRoomTypeHandler)

	// Room inventory
	r.Post("/v1/room-types/{room_type_id}/inventory", app.createRoomInventoryHandler)
	r.Get("/v1/room-types/{room_type_id}/inventory", app.listRoomInventoryHandler)
	r.Get("/v1/room-inventory/{id}", app.getRoomInventoryHandler)
	r.Put("/v1/room-inventory/{id}", app.updateRoomInventoryHandler)
	r.Patch("/v1/room-inventory/{id}", app.patchRoomInventoryHandler)
	r.Delete("/v1/room-inventory/{id}", app.deleteRoomInventoryHandler)

	// Bookings
	r.Post("/v1/bookings", app.createBookingHandler)
	r.Get("/v1/bookings/{id}", app.getBookingHandler)
	r.Post("/v1/bookings/{id}/cancel", app.cancelBookingHandler)

	r.NotFound(app.notFoundResponse)
	r.MethodNotAllowed(app.methodNotAllowedResponse)

	return r
}
