package restaurants

import "time"

type Restaurant struct {
	ID          string    `json:"id"`
	OwnerID     string    `json:"owner_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	ImageURL    string    `json:"image_url,omitempty"`
	Address     string    `json:"address"`
	CuisineType string    `json:"cuisine_type"`
	IsOpen      bool      `json:"is_open"`
	Rating      int       `json:"rating"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Review struct {
	ID               string    `json:"id"`
	CustomerID       *string   `json:"customer_id,omitempty"`
	RestaurantID     *string   `json:"restaurant_id,omitempty"`
	DriverID         *string   `json:"driver_id,omitempty"`
	OrderID          *string   `json:"order_id,omitempty"`
	DriverRating     *int      `json:"driver_rating,omitempty"`
	RestaurantRating int       `json:"restaurant_rating"`
	Comment          *string   `json:"comment,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

type OrderStatus string

const (
	Pending   OrderStatus = "PENDING"
	Confirmed OrderStatus = "CONFIRMED"
	Preparing OrderStatus = "PREPARING"
	Ready     OrderStatus = "READY"
	PickedUp  OrderStatus = "PICKED_UP"
	Delivered OrderStatus = "DELIVERED"
	Cancelled OrderStatus = "CANCELLED"
)

type Order struct {
	ID                   string      `json:"id"`
	CustomerID           string      `json:"customer_id"`
	RestaurantID         string      `json:"restaurant_id"`
	DriverID             string      `json:"driver_id"`
	Status               OrderStatus `json:"status"`
	TotalAmount          float64     `json:"total_amount"`
	DeliveryAddress      string      `json:"delivery_address"`
	TransactionReference string      `json:"transaction_reference"`
	CreatedAt            time.Time   `json:"created_at"`
	UpdatedAt            time.Time   `json:"updated_at"`
}

type OrderItem struct {
	ID         string    `json:"id"`
	OrderID    string    `json:"order_id"`
	MenuItemID *string   `json:"menu_item_id"` // nullable
	Quantity   int       `json:"quantity"`
	UnitPrice  float64   `json:"unit_price"`
	CreatedAt  time.Time `json:"created_at"`
}

type MenuCategory struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	RestaurantID string    `json:"restaurant_id"`
	CreatedAt    time.Time `json:"created_at"`
}

type MenuItem struct {
	ID           string    `json:"id"`
	CategoryID   string    `json:"category_id"`
	RestaurantID string    `json:"restaurant_id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	Price        float64   `json:"price"`
	ImageURL     string    `json:"image_url"`
	IsAvailable  bool      `json:"is_available"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
