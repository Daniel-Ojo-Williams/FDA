package auth

import (
	"github.com/daniel-ojo-williams/FDA/backend/internal/modules/users"
	"github.com/daniel-ojo-williams/FDA/backend/internal/shared"
)

type LoginRequestDto struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginResponseDto struct {
	User        users.User `json:"user"`
	AccessToken string     `json:"access_token"`
}

type RegisterRequestDto struct {
	Email     string         `json:"email" validate:"required,email"`
	Password  string         `json:"password" validate:"required"`
	Role      shared.UserRole `json:"role" validate:"required,oneof=CUSTOMER RESTAURANT_OWNER DRIVER"`
	FirstName string         `json:"first_name" validate:"required"`
	LastName  string         `json:"last_name" validate:"required"`
}
