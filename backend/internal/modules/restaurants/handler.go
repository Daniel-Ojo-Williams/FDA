package restaurants

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/daniel-ojo-williams/FDA/backend/internal/helpers"
	"github.com/daniel-ojo-williams/FDA/backend/internal/shared"
)

type RestaurantHandler struct {
	service RestaurantService
	logger  *slog.Logger
}

func NewRestaurantHandler(logger *slog.Logger, service RestaurantService) *RestaurantHandler {
	return &RestaurantHandler{service: service, logger: logger}
}

func (h *RestaurantHandler) CreateRestaurant() http.HandlerFunc {
	return helpers.Handler(h.logger, "RestaurantHandler.CreateRestaurant", func(w http.ResponseWriter, r *http.Request) error {
		authPayload, ok := r.Context().Value(shared.JwtPayload{}).(*shared.JwtPayload)
		if !ok {
			return helpers.NewErrWithStatus(http.StatusUnauthorized, "Unauthorized", "UNAUTHORIZED")
		}
		var body CreateRestaurantDto
		if err := helpers.DecodeJSONBody(w, r, &body); err != nil {
			return helpers.NewErrWithStatus(http.StatusBadRequest, err.Error(), "INVALID_REQUEST_BODY")
		}
		if err := helpers.ValidateRequestBody(&body); err != nil {
			return helpers.NewErrWithStatus(http.StatusUnprocessableEntity, err.Error(), "VALIDATION_FAILED")
		}

		restaurant, err := h.service.CreateRestaurant(r.Context(), authPayload.Sub, CreateRestaurantDto{Name: body.Name, Address: body.Address, Description: body.Description, CuisineType: body.CuisineType, ImageUrl: body.ImageUrl})
		if err != nil {
			if errors.Is(err, ErrExistingOwnerRestaurant) {
				return helpers.NewErrWithStatus(http.StatusConflict, "You already have a restaurant", "RESTAURANT_EXISTS_ALREADY")
			}

			return helpers.NewErrWithStatus(http.StatusInternalServerError, err.Error(), "UNKNOWN_ERROR")
		}

		return helpers.Response(w, "Restaurant created successfully", http.StatusCreated, restaurant)
	})
}

func (h *RestaurantHandler) GetOwnerRestaurant() http.HandlerFunc {
	return helpers.Handler(h.logger, "RestaurantHandler.CreateRestaurant", func(w http.ResponseWriter, r *http.Request) error {
		authPayload, ok := r.Context().Value(shared.JwtPayload{}).(*shared.JwtPayload)
		if !ok {
			return helpers.NewErrWithStatus(http.StatusUnauthorized, "Unauthorized", "UNAUTHORIZED")
		}

		restaurant, err := h.service.GetOwnerRestaurant(r.Context(), authPayload.Sub)
		if err != nil {
			if errors.Is(err, ErrNoRestaurantFound) {
				return helpers.EmptyResponse(w, "You don't have a restaurant yet.", http.StatusOK)
			}

			return helpers.NewErrWithStatus(http.StatusInternalServerError, err.Error(), "UNKNOWN_ERROR")
		}

		return helpers.Response(w, "Restaurant fetched successfully", http.StatusOK, restaurant)
	})
}

func (h *RestaurantHandler) FindRestaurantById() http.HandlerFunc {
	return helpers.Handler(h.logger, "RestaurantHandler.CreateRestaurant", func(w http.ResponseWriter, r *http.Request) error {
		restaurantId := r.PathValue("restaurant_id")

		restaurant, err := h.service.FindById(r.Context(), restaurantId)
		if err != nil {
			if errors.Is(err, ErrNoRestaurantFound) {
				return helpers.NewErrWithStatus(http.StatusNotFound, "Restaurant not found", "NOT_FOUND")
			}

			return helpers.NewErrWithStatus(http.StatusInternalServerError, err.Error(), "UNKNOWN_ERROR")
		}

		return helpers.Response(w, "Restaurant fetched successfully", http.StatusOK, restaurant)
	})
}

func (h *RestaurantHandler) UpdateRestaurant() http.HandlerFunc {
	return helpers.Handler(h.logger, "RestaurantHandler.CreateRestaurant", func(w http.ResponseWriter, r *http.Request) error {
		restaurantId := r.PathValue("restaurant_id")
		authPayload, ok := r.Context().Value(shared.JwtPayload{}).(*shared.JwtPayload)
		if !ok {
			return helpers.NewErrWithStatus(http.StatusUnauthorized, "Unauthorized", "UNAUTHORIZED")
		}

		var body UpdateRestaurantDto
		if err := helpers.DecodeJSONBody(w, r, &body); err != nil {
			return helpers.NewErrWithStatus(http.StatusBadRequest, err.Error(), "INVALID_REQUEST_BODY")
		}

		restaurant, err := h.service.Update(r.Context(), authPayload.Sub, restaurantId, body)
		if err != nil {
			if errors.Is(err, ErrNoRestaurantFound) {
				return helpers.NewErrWithStatus(http.StatusNotFound, "Restaurant not found", "NOT_FOUND")
			}

			if errors.Is(err, ErrNotOwner) {
				return helpers.NewErrWithStatus(http.StatusForbidden, "Access denied", "NOT_RESTAURANT_OWNER")
			}

			return helpers.NewErrWithStatus(http.StatusInternalServerError, err.Error(), "UNKNOWN_ERROR")
		}

		return helpers.Response(w, "Restaurant updated successfully", http.StatusOK, restaurant)
	})
}
