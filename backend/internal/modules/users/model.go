package users

import (
	"time"

	"github.com/daniel-ojo-williams/FDA/backend/internal/shared"
)

type User struct {
	ID        string          `json:"id"`
	Email     string          `json:"email"`
	FirstName string          `json:"first_name"`
	LastName  string          `json:"last_name"`
	Role      shared.UserRole `json:"role"`
	Password  string          `json:"-"`
	PushToken string          `json:"-"`
	IsOnline  bool            `json:"is_online"`
	CreatedAt *time.Time      `json:"created_at"`
	UpdatedAt *time.Time      `json:"updated_at"`
}
