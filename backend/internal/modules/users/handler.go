package users

import (
	"log/slog"
	"net/http"

	"github.com/daniel-ojo-williams/FDA/backend/internal/helpers"
	"github.com/daniel-ojo-williams/FDA/backend/internal/shared"
)

type UserHandler struct {
	service UsersService
	logger  *slog.Logger
}

func NewUserHandler(logger *slog.Logger, service UsersService) *UserHandler {
	handler := &UserHandler{logger: logger, service: service}

	return handler
}

func (h *UserHandler) GetProfile() http.HandlerFunc {
	return helpers.Handler(h.logger, "UserHandler.GetProfile", func(w http.ResponseWriter, r *http.Request) error {
		authPayload, ok := r.Context().Value(shared.JwtPayload{}).(*shared.JwtPayload)
		if !ok {
			return helpers.NewErrWithStatus(http.StatusUnauthorized, "Unauthorized", "UNAUTHORIZED")
		}

		user, err := h.service.GetUserByID(r.Context(), authPayload.Sub)
		if err != nil {
			return helpers.NewErrWithStatus(http.StatusInternalServerError, err.Error(), "UNKNOWN_ERROR")
		}

		if user == nil {
			return helpers.EmptyResponse(w, "User not found", http.StatusNotFound)
		}
		return helpers.Response(w, "Profile fetched successfully", http.StatusOK, user)
	})
}

