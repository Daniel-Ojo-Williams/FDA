package restaurants

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PGRestaurantRepository struct {
	db *pgxpool.Pool
}

func NewPGRestaurantRepository(db *pgxpool.Pool) *PGRestaurantRepository {
	return &PGRestaurantRepository{db: db}
}

func (r *PGRestaurantRepository) CreateRestaurant(ctx context.Context, restaurant *Restaurant) error {
	query := `INSERT INTO restaurants (name, description, address, cuisine_type, image_url, owner_id) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at, updated_at`
	err := r.db.QueryRow(ctx, query, restaurant.Name, restaurant.Description, restaurant.Address, restaurant.CuisineType, restaurant.ImageURL, restaurant.OwnerID).Scan(&restaurant.ID, &restaurant.CreatedAt, &restaurant.UpdatedAt)
	return err
}

func (r *PGRestaurantRepository) GetOwnerRestaurant(ctx context.Context, OwnerID string) (*Restaurant, error) {
	query := `SELECT id, description, name, address, cuisine_type, image_url, owner_id, created_at, updated_at, is_open
		FROM restaurants
		WHERE owner_id = $1`
	restaurant := &Restaurant{}
	err := r.db.QueryRow(
		ctx, query, OwnerID,
	).Scan(
		&restaurant.ID,
		&restaurant.Description,
		&restaurant.Name,
		&restaurant.Address,
		&restaurant.CuisineType,
		&restaurant.ImageURL,
		&restaurant.OwnerID,
		&restaurant.CreatedAt,
		&restaurant.UpdatedAt,
		&restaurant.IsOpen,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return restaurant, nil
}

func (r *PGRestaurantRepository) FindById(ctx context.Context, id string) (*Restaurant, error) {
	query := `SELECT id, description, name, address, cuisine_type, image_url, owner_id, created_at, updated_at, is_open
		FROM restaurants
		WHERE id = $1`
	restaurant := &Restaurant{}
	err := r.db.QueryRow(
		ctx, query, id,
	).Scan(
		&restaurant.ID,
		&restaurant.Description,
		&restaurant.Name,
		&restaurant.Address,
		&restaurant.CuisineType,
		&restaurant.ImageURL,
		&restaurant.OwnerID,
		&restaurant.CreatedAt,
		&restaurant.UpdatedAt,
		&restaurant.IsOpen,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return restaurant, nil
}

func (r *PGRestaurantRepository) Update(ctx context.Context, id string, input UpdateRestaurantDto) (*Restaurant, error) {
	updates := []string{}
	args := []any{}
	argID := 0

	if input.Name != nil {
		argID++
		updates = append(updates, fmt.Sprintf("name = $%d", argID))
		args = append(args, input.Name)
	}

	if input.Description != nil {
		argID++
		updates = append(updates, fmt.Sprintf("description = $%d", argID))
		args = append(args, input.Description)
	}

	if input.Address != nil {
		argID++
		updates = append(updates, fmt.Sprintf("address = $%d", argID))
		args = append(args, input.Address)
	}

	if input.CuisineType != nil {
		argID++
		updates = append(updates, fmt.Sprintf("cuisine_type = $%d", argID))
		args = append(args, input.CuisineType)
	}

	if input.ImageUrl != nil {
		argID++
		updates = append(updates, fmt.Sprintf("image_url = $%d", argID))
		args = append(args, input.ImageUrl)
	}

	if input.IsOpen != nil {
		argID++
		updates = append(updates, fmt.Sprintf("is_open = $%d", argID))
		args = append(args, input.IsOpen)
	}

	if argID == 0 {
		return nil, nil
	}

	totalUpdates := strings.Join(updates, ", ")
	argID++

	query := fmt.Sprintf(
		`UPDATE restaurants SET %s WHERE id = $%d
			RETURNING id, description, name, address, cuisine_type, image_url, owner_id, created_at, updated_at, is_open
		`,
		totalUpdates, argID,
	)

	args = append(args, id)

	restaurant := &Restaurant{}
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&restaurant.ID,
		&restaurant.Description,
		&restaurant.Name,
		&restaurant.Address,
		&restaurant.CuisineType,
		&restaurant.ImageURL,
		&restaurant.OwnerID,
		&restaurant.CreatedAt,
		&restaurant.UpdatedAt,
		&restaurant.IsOpen,
	)

	if err != nil {
		return nil, err
	}

	return restaurant, nil
}
