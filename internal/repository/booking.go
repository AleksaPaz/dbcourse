package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotel.booking.natali/internal/domain"
	"hotel.booking.natali/internal/repository/queries"
)

// CreateBooking создаёт бронирование и резервирует номера в одной транзакции.
func (r *PostgresRepository) CreateBooking(
	ctx context.Context,
	booking domain.Booking,
	items []domain.BookingItem,
) (domain.Booking, []domain.BookingItem, error) {
	// Проверяем обязательные данные.
	if booking.UserID == uuid.Nil ||
		booking.HotelID == uuid.Nil ||
		len(items) == 0 {
		return domain.Booking{}, nil, ErrInvalidBooking
	}

	// Проверяем даты и вычисляем количество ночей.
	checkIn := booking.CheckIn.Time()
	checkOut := booking.CheckOut.Time()

	checkInDate := time.Date(
		checkIn.Year(), checkIn.Month(), checkIn.Day(),
		0, 0, 0, 0, time.UTC,
	)
	checkOutDate := time.Date(
		checkOut.Year(), checkOut.Month(), checkOut.Day(),
		0, 0, 0, 0, time.UTC,
	)

	if booking.CheckIn.Time().IsZero() || booking.CheckOut.Time().IsZero() ||
		!checkOutDate.After(checkInDate) {
		return domain.Booking{}, nil, ErrInvalidBooking
	}

	nights := int(checkOutDate.Sub(checkInDate) / (24 * time.Hour))
	if nights <= 0 {
		return domain.Booking{}, nil, ErrInvalidBooking
	}

	// Проверяем позиции и исключаем повторяющиеся типы номеров.
	seenRoomTypes := make(map[uuid.UUID]struct{}, len(items))

	for _, item := range items {
		if item.RoomTypeID == uuid.Nil || item.RoomsCount <= 0 {
			return domain.Booking{}, nil, ErrInvalidBooking
		}

		if _, exists := seenRoomTypes[item.RoomTypeID]; exists {
			return domain.Booking{}, nil, ErrInvalidBooking
		}

		seenRoomTypes[item.RoomTypeID] = struct{}{}
	}

	// Сортируем позиции, чтобы уменьшить риск взаимных блокировок.
	sort.Slice(items, func(i, j int) bool {
		return items[i].RoomTypeID.String() < items[j].RoomTypeID.String()
	})

	// Начинаем транзакцию.
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.Booking{}, nil, fmt.Errorf("begin booking transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Проверяем связанные сущности внутри транзакции. Блокировки FOR KEY SHARE
	// не дают удалить их до завершения создания бронирования.
	var existingID uuid.UUID
	err = tx.QueryRow(ctx, queries.LockUserForBooking, booking.UserID).Scan(&existingID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Booking{}, nil, ErrNotFound
	}
	if err != nil {
		return domain.Booking{}, nil, fmt.Errorf("check booking user: %w", err)
	}

	err = tx.QueryRow(ctx, queries.LockHotelForBooking, booking.HotelID).Scan(&existingID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Booking{}, nil, ErrNotFound
	}
	if err != nil {
		return domain.Booking{}, nil, fmt.Errorf("check booking hotel: %w", err)
	}

	// Резервируем номера и рассчитываем общую стоимость.
	var totalPrice float64

	for _, item := range items {
		err = tx.QueryRow(
			ctx,
			queries.LockRoomTypeForBooking,
			item.RoomTypeID,
			booking.HotelID,
		).Scan(&existingID)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Booking{}, nil, ErrNotFound
		}
		if err != nil {
			return domain.Booking{}, nil, fmt.Errorf("check booking room type: %w", err)
		}
		rows, err := tx.Query(
			ctx,
			queries.ReserveRoomInventory,
			item.RoomsCount,
			booking.HotelID,
			item.RoomTypeID,
			booking.CheckIn,
			booking.CheckOut,
		)
		if err != nil {
			return domain.Booking{}, nil, fmt.Errorf("reserve room inventory: %w", err)
		}

		var reservedNights int
		var itemTotal float64

		for rows.Next() {
			var stayDate domain.Date
			var price float64

			if err := rows.Scan(&stayDate, &price); err != nil {
				rows.Close()
				return domain.Booking{}, nil, fmt.Errorf("scan reserved inventory: %w", err)
			}

			reservedNights++
			itemTotal += price * float64(item.RoomsCount)
		}

		rowsErr := rows.Err()
		rows.Close()

		if rowsErr != nil {
			return domain.Booking{}, nil, fmt.Errorf("iterate reserved inventory: %w", rowsErr)
		}

		// Если хотя бы на одну ночь нет доступных номеров,
		// откатываем всю транзакцию.
		if reservedNights != nights {
			return domain.Booking{}, nil, fmt.Errorf(
				"%w: hotel_id=%s room_type_id=%s rooms_count=%d check_in=%s check_out=%s expected_nights=%d reserved_nights=%d",
				ErrInsufficientInventory,
				booking.HotelID,
				item.RoomTypeID,
				item.RoomsCount,
				booking.CheckIn.String(),
				booking.CheckOut.String(),
				nights,
				reservedNights,
			)
		}

		totalPrice += itemTotal
	}

	// Округляем итог до двух знаков после запятой.
	totalPrice = math.Round(totalPrice*100) / 100

	booking.TotalPrice = totalPrice
	booking.Status = domain.BookingStatusConfirmed

	// Создаём основную запись бронирования.
	err = tx.QueryRow(
		ctx,
		queries.CreateBooking,
		booking.UserID,
		booking.HotelID,
		booking.CheckIn,
		booking.CheckOut,
		booking.Status,
		booking.TotalPrice,
	).Scan(
		&booking.ID,
		&booking.UserID,
		&booking.HotelID,
		&booking.CheckIn,
		&booking.CheckOut,
		&booking.Status,
		&booking.TotalPrice,
		&booking.CreatedAt,
	)
	if err != nil {
		return domain.Booking{}, nil, fmt.Errorf("create booking: %w", err)
	}

	// Создаём позиции бронирования.
	createdItems := make([]domain.BookingItem, 0, len(items))

	for _, item := range items {
		item.BookingID = booking.ID

		err := tx.QueryRow(
			ctx,
			queries.CreateBookingItem,
			item.BookingID,
			item.RoomTypeID,
			item.RoomsCount,
		).Scan(
			&item.ID,
			&item.BookingID,
			&item.RoomTypeID,
			&item.RoomsCount,
		)
		if err != nil {
			return domain.Booking{}, nil, fmt.Errorf("create booking item: %w", err)
		}

		createdItems = append(createdItems, item)
	}

	// Фиксируем транзакцию.
	if err := tx.Commit(ctx); err != nil {
		return domain.Booking{}, nil, fmt.Errorf("commit booking transaction: %w", err)
	}

	return booking, createdItems, nil
}

// GetBookingByID возвращает бронирование и его позиции по идентификатору.
func (r *PostgresRepository) GetBookingByID(
	ctx context.Context,
	id uuid.UUID,
) (domain.Booking, []domain.BookingItem, error) {
	var booking domain.Booking

	err := r.db.QueryRow(
		ctx,
		queries.GetBookingByID,
		id,
	).Scan(
		&booking.ID,
		&booking.UserID,
		&booking.HotelID,
		&booking.CheckIn,
		&booking.CheckOut,
		&booking.Status,
		&booking.TotalPrice,
		&booking.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Booking{}, nil, ErrNotFound
	}

	if err != nil {
		return domain.Booking{}, nil, fmt.Errorf("get booking: %w", err)
	}

	rows, err := r.db.Query(
		ctx,
		queries.GetBookingItems,
		booking.ID,
	)
	if err != nil {
		return domain.Booking{}, nil, fmt.Errorf("get booking items: %w", err)
	}
	defer rows.Close()

	items := make([]domain.BookingItem, 0)

	for rows.Next() {
		var item domain.BookingItem

		if err := rows.Scan(
			&item.ID,
			&item.BookingID,
			&item.RoomTypeID,
			&item.RoomsCount,
		); err != nil {
			return domain.Booking{}, nil, fmt.Errorf("scan booking item: %w", err)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return domain.Booking{}, nil, fmt.Errorf("iterate booking items: %w", err)
	}

	return booking, items, nil
}

// ListBookingsByUserID возвращает все бронирования пользователя.
func (r *PostgresRepository) ListBookingsByUserID(
	ctx context.Context,
	userID uuid.UUID,
) ([]domain.Booking, error) {
	rows, err := r.db.Query(
		ctx,
		queries.ListBookingsByUserID,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list user bookings: %w", err)
	}
	defer rows.Close()

	bookings := make([]domain.Booking, 0)

	for rows.Next() {
		var booking domain.Booking

		err := rows.Scan(
			&booking.ID,
			&booking.UserID,
			&booking.HotelID,
			&booking.CheckIn,
			&booking.CheckOut,
			&booking.Status,
			&booking.TotalPrice,
			&booking.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}

		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate bookings: %w", err)
	}

	return bookings, nil
}

// CancelBooking отменяет бронирование и возвращает номера в инвентарь.
func (r *PostgresRepository) CancelBooking(
	ctx context.Context,
	bookingID uuid.UUID,
	userID uuid.UUID,
) error {
	if bookingID == uuid.Nil || userID == uuid.Nil {
		return ErrInvalidBooking
	}

	// Начинаем транзакцию, чтобы отмена и восстановление инвентаря
	// выполнились как единая операция.
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin cancellation transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(context.Background())
	}()

	// Блокируем бронирование, чтобы два запроса не отменили его одновременно.
	var booking domain.Booking

	err = tx.QueryRow(
		ctx,
		queries.GetBookingForUpdate,
		bookingID,
		userID,
	).Scan(
		&booking.ID,
		&booking.HotelID,
		&booking.CheckIn,
		&booking.CheckOut,
		&booking.Status,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("get booking for cancellation: %w", err)
	}

	// Отменять можно только подтверждённое бронирование.
	if booking.Status != domain.BookingStatusConfirmed {
		return ErrInvalidBooking
	}

	checkIn := booking.CheckIn.Time()
	checkOut := booking.CheckOut.Time()

	nights := int(checkOut.Sub(checkIn) / (24 * time.Hour))
	if nights <= 0 {
		return ErrInvalidBooking
	}

	// Получаем позиции бронирования.
	rows, err := tx.Query(
		ctx,
		queries.GetBookingItems,
		bookingID,
	)
	if err != nil {
		return fmt.Errorf("get booking items: %w", err)
	}

	var items []domain.BookingItem

	for rows.Next() {
		var item domain.BookingItem

		if err := rows.Scan(
			&item.ID,
			&item.BookingID,
			&item.RoomTypeID,
			&item.RoomsCount,
		); err != nil {
			rows.Close()
			return fmt.Errorf("scan booking item: %w", err)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate booking items: %w", err)
	}
	rows.Close()

	if len(items) == 0 {
		return ErrInvalidBooking
	}

	// Возвращаем номера для каждой позиции бронирования.
	for _, item := range items {
		inventoryRows, err := tx.Query(
			ctx,
			queries.RestoreRoomInventory,
			item.RoomsCount,
			item.RoomTypeID,
			booking.HotelID,
			booking.CheckIn,
			booking.CheckOut,
		)
		if err != nil {
			return fmt.Errorf("restore room inventory: %w", err)
		}

		restoredNights := 0

		for inventoryRows.Next() {
			var stayDate domain.Date

			if err := inventoryRows.Scan(&stayDate); err != nil {
				inventoryRows.Close()
				return fmt.Errorf("scan restored inventory date: %w", err)
			}

			restoredNights++
		}

		if err := inventoryRows.Err(); err != nil {
			inventoryRows.Close()
			return fmt.Errorf("iterate restored inventory: %w", err)
		}
		inventoryRows.Close()

		// Если не удалось восстановить все ночи, отмену не выполняем.
		if restoredNights != nights {
			return fmt.Errorf(
				"restore room inventory: expected %d dates, restored %d",
				nights,
				restoredNights,
			)
		}
	}

	// Меняем статус бронирования только после восстановления инвентаря.
	_, err = tx.Exec(
		ctx,
		queries.CancelBooking,
		bookingID,
		userID,
	)
	if err != nil {
		return fmt.Errorf("cancel booking: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit cancellation transaction: %w", err)
	}

	return nil
}
