package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hotel.booking.natali/internal/domain"
	"hotel.booking.natali/internal/repository/queries"
)

// CreateRoomType сохраняет новую категорию номеров в базе данных.
func (r *PostgresRepository) CreateRoomType(
	ctx context.Context,
	roomType domain.RoomType,
) (domain.RoomType, error) {
	err := r.db.QueryRow(
		ctx,
		queries.CreateRoomType,
		roomType.HotelID,
		roomType.Name,
		roomType.Capacity,
		roomType.TotalRooms,
		roomType.Description,
	).Scan(
		&roomType.ID,
		&roomType.HotelID,
		&roomType.Name,
		&roomType.Capacity,
		&roomType.TotalRooms,
		&roomType.Description,
	)
	if err != nil {
		return domain.RoomType{}, fmt.Errorf("create room type: %w", err)
	}

	return roomType, nil
}

// GetRoomTypeByID возвращает категорию номеров по идентификатору.
func (r *PostgresRepository) GetRoomTypeByID(
	ctx context.Context,
	id uuid.UUID,
) (domain.RoomType, error) {
	var roomType domain.RoomType

	err := r.db.QueryRow(
		ctx,
		queries.GetRoomTypeByID,
		id,
	).Scan(
		&roomType.ID,
		&roomType.HotelID,
		&roomType.Name,
		&roomType.Capacity,
		&roomType.TotalRooms,
		&roomType.Description,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.RoomType{}, ErrNotFound
	}
	if err != nil {
		return domain.RoomType{}, fmt.Errorf("get room type: %w", err)
	}

	return roomType, nil
}

// ListRoomTypes возвращает все категории номеров конкретного отеля.
func (r *PostgresRepository) ListRoomTypes(
	ctx context.Context,
	hotelID uuid.UUID,
) ([]domain.RoomType, error) {
	rows, err := r.db.Query(
		ctx,
		queries.ListRoomTypes,
		hotelID,
	)
	if err != nil {
		return nil, fmt.Errorf("get room types: %w", err)
	}
	defer rows.Close()

	roomTypes := make([]domain.RoomType, 0)

	for rows.Next() {
		var roomType domain.RoomType

		err := rows.Scan(
			&roomType.ID,
			&roomType.HotelID,
			&roomType.Name,
			&roomType.Capacity,
			&roomType.TotalRooms,
			&roomType.Description,
		)
		if err != nil {
			return nil, fmt.Errorf("scan room type: %w", err)
		}

		roomTypes = append(roomTypes, roomType)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate room types: %w", err)
	}

	return roomTypes, nil
}

// UpdateRoomType обновляет информацию о категории номеров.
func (r *PostgresRepository) UpdateRoomType(
	ctx context.Context,
	roomType domain.RoomType,
) (domain.RoomType, error) {
	err := r.db.QueryRow(
		ctx,
		queries.UpdateRoomType,
		roomType.ID,
		roomType.Name,
		roomType.Capacity,
		roomType.TotalRooms,
		roomType.Description,
	).Scan(
		&roomType.ID,
		&roomType.HotelID,
		&roomType.Name,
		&roomType.Capacity,
		&roomType.TotalRooms,
		&roomType.Description,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.RoomType{}, ErrNotFound
	}
	if err != nil {
		return domain.RoomType{}, fmt.Errorf("update room type: %w", err)
	}

	return roomType, nil
}

// DeleteRoomType удаляет категорию номеров по идентификатору.
func (r *PostgresRepository) DeleteRoomType(
	ctx context.Context,
	id uuid.UUID,
) error {
	tag, err := r.db.Exec(
		ctx,
		queries.DeleteRoomType,
		id,
	)
	if err != nil {
		return fmt.Errorf("delete room type: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
