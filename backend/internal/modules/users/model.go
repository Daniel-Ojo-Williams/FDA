package users

import "time"

type UserRole string

const (
	CUSTOMER         UserRole = "CUSTOMER"
	RESTAURANT_OWNER UserRole = "RESTAURANT_OWNER"
	DRIVER           UserRole = "DRIVER"
)

type User struct {
	ID        string     `json:"id"`
	Email     string     `json:"email"`
	FirstName string     `json:"first_name"`
	LastName  string     `json:"last_name"`
	Role      UserRole   `json:"role"`
	Password  string     `json:"password"`
	PushToken string     `json:"-"`
	IsOnline  bool       `json:"is_online"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
