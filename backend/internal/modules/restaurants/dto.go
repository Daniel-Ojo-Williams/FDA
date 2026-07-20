package restaurants

type CreateRestaurantDto struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	Address     string `json:"address" validate:"required"`
	CuisineType string `json:"cuisine_type"`
	ImageUrl    string `json:"image_url"`
}

type UpdateRestaurantDto struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Address     *string `json:"address"`
	CuisineType *string `json:"cuisine_type"`
	ImageUrl    *string `json:"image_url"`
	IsOpen      *bool   `json:"is_open"`
}
