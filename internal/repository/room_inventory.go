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

// Room-inventory
func (r *PostgresRepository) CreateRoomInventory(
	ctx context.Context,
	inventory domain.RoomInventory,
) (domain.RoomInventory, error) {
	query := queries.CreateRoomInventory

	err := r.db.QueryRow(
		ctx,
		query,
		inventory.RoomTypeID,
		inventory.HotelID,
		inventory.StayDate,
		inventory.Price,
		inventory.AvailableRooms,
	).Scan(
		&inventory.ID,
		&inventory.RoomTypeID,
		&inventory.HotelID,
		&inventory.StayDate,
		&inventory.Price,
		&inventory.AvailableRooms,
	)
	if err != nil {
		return domain.RoomInventory{}, fmt.Errorf("create room inventory: %w", err)
	}

	return inventory, nil
}

func (r *PostgresRepository) GetRoomInventoryByID(
	ctx context.Context,
	id uuid.UUID,
) (domain.RoomInventory, error) {
	var inventory domain.RoomInventory

	err := r.db.QueryRow(
		ctx,
		queries.GetRoomInventoryByID,
		id,
	).Scan(
		&inventory.ID,
		&inventory.RoomTypeID,
		&inventory.HotelID,
		&inventory.StayDate,
		&inventory.Price,
		&inventory.AvailableRooms,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.RoomInventory{}, ErrNotFound
		}

		return domain.RoomInventory{}, fmt.Errorf("get room inventory: %w", err)
	}

	return inventory, nil
}

func (r *PostgresRepository) ListRoomInventory(
	ctx context.Context,
	roomTypeID uuid.UUID,
) ([]domain.RoomInventory, error) {
	rows, err := r.db.Query(
		ctx,
		queries.ListRoomInventory,
		roomTypeID,
	)
	if err != nil {
		return nil, fmt.Errorf("list room inventory: %w", err)
	}
	defer rows.Close()

	inventoryList := []domain.RoomInventory{}

	for rows.Next() {
		var inventory domain.RoomInventory

		err := rows.Scan(
			&inventory.ID,
			&inventory.RoomTypeID,
			&inventory.HotelID,
			&inventory.StayDate,
			&inventory.Price,
			&inventory.AvailableRooms,
		)
		if err != nil {
			return nil, fmt.Errorf("scan room inventory: %w", err)
		}

		inventoryList = append(inventoryList, inventory)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate room inventory: %w", err)
	}

	return inventoryList, nil
}

func (r *PostgresRepository) UpdateRoomInventory(
	ctx context.Context,
	inventory domain.RoomInventory,
) (domain.RoomInventory, error) {
	err := r.db.QueryRow(
		ctx,
		queries.UpdateRoomInventory,
		inventory.ID,
		inventory.StayDate,
		inventory.Price,
		inventory.AvailableRooms,
	).Scan(
		&inventory.ID,
		&inventory.RoomTypeID,
		&inventory.HotelID,
		&inventory.StayDate,
		&inventory.Price,
		&inventory.AvailableRooms,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.RoomInventory{}, ErrNotFound
		}

		return domain.RoomInventory{}, fmt.Errorf("update room inventory: %w", err)
	}

	return inventory, nil
}

func (r *PostgresRepository) DeleteRoomInventory(
	ctx context.Context,
	id uuid.UUID,
) error {
	tag, err := r.db.Exec(
		ctx,
		queries.DeleteRoomInventory,
		id,
	)
	if err != nil {
		return fmt.Errorf("delete room inventory: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
