package users

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
	GetUserByID(ctx context.Context, userID string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	CreateUser(ctx context.Context, user *User) error
}

type pGUserRepository struct {
	db *pgxpool.Pool
}

func NewPGUserRepository(db *pgxpool.Pool) UserRepository {
	return &pGUserRepository{
		db: db,
	}
}

func (u *pGUserRepository) GetUserByID(ctx context.Context, userID string) (*User, error) {
	query := `SELECT id, email, first_name, last_name, role, password, is_online, created_at, updated_at FROM users WHERE id = $1`
	row := u.db.QueryRow(ctx, query, userID)

	user := &User{}

	err := row.Scan(&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.Role, &user.Password, &user.IsOnline, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return user, nil
}

func (u *pGUserRepository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	query := `SELECT id, email, first_name, last_name, role, password, is_online, created_at, updated_at FROM users WHERE email = $1`
	row := u.db.QueryRow(ctx, query, email)

	user := &User{}

	err := row.Scan(&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.Role, &user.Password, &user.IsOnline, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return user, nil
}

func (u *pGUserRepository) CreateUser(ctx context.Context, user *User) error {
	query := `INSERT INTO users (email, first_name, last_name, password, role) VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at, updated_at, is_online`
	row := u.db.QueryRow(ctx, query, user.Email, user.FirstName, user.LastName, user.Password, user.Role)
	err := row.Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt, &user.IsOnline)
	return err
}
