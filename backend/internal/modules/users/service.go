package users

import (
	"context"
	"errors"

	"github.com/daniel-ojo-williams/FDA/backend/internal/shared"
)

type UsersService interface {
	GetUserByID(ctx context.Context, userID string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	CreateUser(ctx context.Context, param CreateUserParams) (*User, error)
}

type usersService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) UsersService {
	return &usersService{repo: repo}
}

var ErrUserNotFound = errors.New("User not found")

func (u *usersService) GetUserByID(ctx context.Context, userID string) (*User, error) {
	user, err := u.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, ErrUserNotFound
	}

	return user, nil
}

func (u *usersService) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	user, err := u.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, ErrUserNotFound
	}

	return user, nil
}

type CreateUserParams struct {
	FirstName string
	LastName  string
	Password  string
	Role      shared.UserRole
	Email     string
}

func (u *usersService) CreateUser(ctx context.Context, param CreateUserParams) (*User, error) {
	user := &User{
		FirstName: param.FirstName,
		LastName:  param.LastName,
		Password:  param.Password,
		Role:      param.Role,
		Email:     param.Email,
	}

	err := u.repo.CreateUser(ctx, user)

	if err != nil {
		return nil, err
	}

	return user, nil
}
