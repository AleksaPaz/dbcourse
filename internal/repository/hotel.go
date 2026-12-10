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

// CreateHotel сохраняет новый отель в базе данных.
func (r *PostgresRepository) CreateHotel(
	ctx context.Context,
	hotel domain.Hotel,
) (domain.Hotel, error) {
	err := r.db.QueryRow(
		ctx,
		queries.CreateHotel,
		hotel.Name,
		hotel.City,
		hotel.Address,
		hotel.Description,
		hotel.Rating,
	).Scan(
		&hotel.ID,
		&hotel.Name,
		&hotel.City,
		&hotel.Address,
		&hotel.Description,
		&hotel.Rating,
	)
	if err != nil {
		return domain.Hotel{}, fmt.Errorf("create hotel: %w", err)
	}

	return hotel, nil
}

// GetHotelByID возвращает отель по его идентификатору.
func (r *PostgresRepository) GetHotelByID(
	ctx context.Context,
	id uuid.UUID,
) (domain.Hotel, error) {
	var hotel domain.Hotel

	err := r.db.QueryRow(
		ctx,
		queries.GetHotelByID,
		id,
	).Scan(
		&hotel.ID,
		&hotel.Name,
		&hotel.City,
		&hotel.Address,
		&hotel.Description,
		&hotel.Rating,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Hotel{}, ErrNotFound
	}
	if err != nil {
		return domain.Hotel{}, fmt.Errorf("get hotel: %w", err)
	}

	return hotel, nil
}

// ListHotels возвращает список отелей с фильтром по городу.
func (r *PostgresRepository) ListHotels(
	ctx context.Context,
	city string,
	limit, offset int,
) ([]domain.Hotel, error) {
	rows, err := r.db.Query(
		ctx,
		queries.ListHotels,
		city,
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf("get hotels: %w", err)
	}
	defer rows.Close()

	hotels := make([]domain.Hotel, 0)

	for rows.Next() {
		var hotel domain.Hotel

		err := rows.Scan(
			&hotel.ID,
			&hotel.Name,
			&hotel.City,
			&hotel.Address,
			&hotel.Description,
			&hotel.Rating,
		)
		if err != nil {
			return nil, fmt.Errorf("scan hotel: %w", err)
		}

		hotels = append(hotels, hotel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate hotels: %w", err)
	}

	return hotels, nil
}

// UpdateHotel обновляет информацию об отеле.
func (r *PostgresRepository) UpdateHotel(
	ctx context.Context,
	hotel domain.Hotel,
) (domain.Hotel, error) {
	err := r.db.QueryRow(
		ctx,
		queries.UpdateHotel,
		hotel.ID,
		hotel.Name,
		hotel.City,
		hotel.Address,
		hotel.Description,
		hotel.Rating,
	).Scan(
		&hotel.ID,
		&hotel.Name,
		&hotel.City,
		&hotel.Address,
		&hotel.Description,
		&hotel.Rating,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Hotel{}, ErrNotFound
	}
	if err != nil {
		return domain.Hotel{}, fmt.Errorf("update hotel: %w", err)
	}

	return hotel, nil
}

// DeleteHotel удаляет отель по идентификатору.
func (r *PostgresRepository) DeleteHotel(
	ctx context.Context,
	id uuid.UUID,
) error {
	tag, err := r.db.Exec(ctx, queries.DeleteHotel, id)
	if err != nil {
		return fmt.Errorf("delete hotel: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
