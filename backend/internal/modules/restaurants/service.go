package restaurants

import (
	"context"
	"errors"
)

type RestaurantRepository interface {
	CreateRestaurant(ctx context.Context, restaurant *Restaurant) error
	GetOwnerRestaurant(ctx context.Context, OwnerID string) (*Restaurant, error)
	FindById(ctx context.Context, id string) (*Restaurant, error)
	Update(ctx context.Context, id string, input UpdateRestaurantDto) (*Restaurant, error)
}

type RestaurantService struct {
	repo RestaurantRepository
}

func NewRestaurantService(repo RestaurantRepository) *RestaurantService {
	return &RestaurantService{repo: repo}
}

var ErrExistingOwnerRestaurant = errors.New("Owner already has a restaurant")

func (s *RestaurantService) CreateRestaurant(ctx context.Context, OwnerID string, dto CreateRestaurantDto) (*Restaurant, error) {
	existingRestaurant, err := s.repo.GetOwnerRestaurant(ctx, OwnerID)

	if err != nil {
		return nil, err
	}

	if existingRestaurant != nil {
		return nil, ErrExistingOwnerRestaurant
	}

	restaurant := &Restaurant{
		OwnerID:     OwnerID,
		Name:        dto.Name,
		CuisineType: dto.CuisineType,
		Description: dto.Description,
		Address:     dto.Address,
		ImageURL:    dto.ImageUrl,
	}

	if err = s.repo.CreateRestaurant(ctx, restaurant); err != nil {
		return nil, err
	}

	return restaurant, nil
}

var ErrNoRestaurantFound = errors.New("no restaurant found")

func (s *RestaurantService) GetOwnerRestaurant(ctx context.Context, OwnerID string) (*Restaurant, error) {
	restaurant, err := s.repo.GetOwnerRestaurant(ctx, OwnerID)
	if err != nil {
		return nil, nil
	}

	if restaurant == nil {
		return nil, ErrNoRestaurantFound
	}

	return restaurant, nil
}

func (s *RestaurantService) FindById(ctx context.Context, id string) (*Restaurant, error) {
	restaurant, err := s.repo.FindById(ctx, id)
	if err != nil {
		return nil, nil
	}

	if restaurant == nil {
		return nil, ErrNoRestaurantFound
	}

	return restaurant, nil
}

var ErrNotOwner = errors.New("not restaurant owner")

func (s *RestaurantService) Update(ctx context.Context, ownerID, id string, input UpdateRestaurantDto) (*Restaurant, error) {
	existing, err := s.repo.FindById(ctx, id)
	if err != nil {
		return nil, nil
	}

	if existing == nil {
		return nil, ErrNoRestaurantFound
	}


	if input == (UpdateRestaurantDto{}) {
		return existing, nil
	}

	if existing.OwnerID != ownerID {
		return nil, ErrNotOwner
	}

	restaurant, err := s.repo.Update(ctx, id, input)

	if err != nil {
		return nil, err
	}

	return restaurant, nil
}
