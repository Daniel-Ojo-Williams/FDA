package shared

type UserRole string

const (
	CUSTOMER         UserRole = "CUSTOMER"
	RESTAURANT_OWNER UserRole = "RESTAURANT_OWNER"
	DRIVER           UserRole = "DRIVER"
)

type JwtPayload struct {
	Sub  string
	Role UserRole
}