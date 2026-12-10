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

func (r *PostgresRepository) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	err := r.db.QueryRow(ctx, queries.CreateUser,
		user.Name, user.Surname, user.Phone, user.Email,
	).Scan(&user.ID, &user.Name, &user.Surname, &user.Phone, &user.Email)
	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

func (r *PostgresRepository) GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	var user domain.User
	err := r.db.QueryRow(ctx, queries.GetUserByID, id).Scan(
		&user.ID, &user.Name, &user.Surname, &user.Phone, &user.Email,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, ErrNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func (r *PostgresRepository) ListUsers(ctx context.Context, limit, offset int) ([]domain.User, error) {
	rows, err := r.db.Query(ctx, queries.ListUsers, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := make([]domain.User, 0)
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Surname, &user.Phone, &user.Email); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

func (r *PostgresRepository) UpdateUser(ctx context.Context, user domain.User) (domain.User, error) {
	err := r.db.QueryRow(ctx, queries.UpdateUser,
		user.ID, user.Name, user.Surname, user.Phone, user.Email,
	).Scan(&user.ID, &user.Name, &user.Surname, &user.Phone, &user.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, ErrNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("update user: %w", err)
	}
	return user, nil
}

func (r *PostgresRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, queries.DeleteUser, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
