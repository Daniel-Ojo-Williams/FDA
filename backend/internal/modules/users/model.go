package users

import "time"

type UserRole string

const (
	CUSTOMER         UserRole = "CUSTOMER"
	RESTAURANT_OWNER UserRole = "RESTAURANT_OWNER"
	DRIVER           UserRole = "DRIVER"
)

type User struct {
	ID        string
	Email     string
	FirstName string
	LastName  string
	Role      UserRole
	Password  string
	PushToken string
	IsOnline  bool
	CreatedAt *time.Time
	UpdatedAt *time.Time
}
