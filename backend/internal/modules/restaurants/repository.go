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

	if input.Name != nil {
		
		updates = append(updates, fmt.Sprintf("name = %s", *input.Name))
	}

	if input.Description != nil {
		
		updates = append(updates, fmt.Sprintf("description = %s", *input.Description))
	}

	if input.Address != nil {
		
		updates = append(updates, fmt.Sprintf("address = %s", *input.Address))
	}

	if input.CuisineType != nil {
		
		updates = append(updates, fmt.Sprintf("cuisine_type = %s", *input.CuisineType))
	}

	if input.ImageUrl != nil {
		
		updates = append(updates, fmt.Sprintf("image_url = %s", *input.ImageUrl))
	}

	if input.IsOpen != nil {
		
		updates = append(updates, fmt.Sprintf("is_open = %v", *input.IsOpen))
	}

	

	totalUpdates := strings.Join(updates, ", ")

	query := fmt.Sprintf(
		`UPDATE restaurants SET %s WHERE id = $1
			RETURNING id, description, name, address, cuisine_type, image_url, owner_id, created_at, updated_at, is_open
		`,
		totalUpdates,
	)
	fmt.Println(query)
	restaurant := &Restaurant{}
	err := r.db.QueryRow(ctx, query, id).Scan(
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
