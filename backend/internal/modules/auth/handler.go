package auth

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/daniel-ojo-williams/FDA/backend/internal/helpers"
	"github.com/daniel-ojo-williams/FDA/backend/internal/modules/users"
)

type AuthHandler struct {
	service AuthService
	logger *slog.Logger
}

func NewAuthHandler(logger *slog.Logger, service AuthService) *AuthHandler {
	return &AuthHandler{
		service: service,
		logger: logger,
	}
}

func (a *AuthHandler) Register() http.HandlerFunc {
	return helpers.Handler(a.logger, "AuthHandler.Register", func(w http.ResponseWriter, r *http.Request) error {
		var body RegisterRequestDto
		if err := helpers.DecodeJSONBody(w, r, &body); err != nil {
			return helpers.NewErrWithStatus(http.StatusUnprocessableEntity, err.Error(), "INVALID_REQUEST_BODY")
		}

		if err := helpers.ValidateRequestBody(body); err != nil {
			return helpers.NewErrWithStatus(http.StatusUnprocessableEntity, err.Error(), "VALIDATION_FAILED")
		}

		resp, err := a.service.Register(r.Context(), body)

		if err != nil {
			if errors.Is(err, ErrUserAlreadyExists) {
				return helpers.NewErrWithStatus(http.StatusUnauthorized, "Account already exists", "CONFLICTING_ACCOUNT`")
			}

			return helpers.NewErrWithStatus(http.StatusInternalServerError, err.Error(), "UNKNOWN_ERROR")
		}

		return helpers.Response(w, "Registration successful", http.StatusCreated, resp)
	})
}

func (a *AuthHandler) Login() http.HandlerFunc {
	return helpers.Handler(a.logger, "AuthHandler.Login", func(w http.ResponseWriter, r *http.Request) error {
		var body LoginRequestDto
		if err := helpers.DecodeJSONBody(w, r, &body); err != nil {
			return helpers.NewErrWithStatus(http.StatusUnprocessableEntity, err.Error(), "INVALID_REQUEST_BODY")
		}

		if err := helpers.ValidateRequestBody(body); err != nil {
			return helpers.NewErrWithStatus(http.StatusUnprocessableEntity, err.Error(), "VALIDATION_FAILED")
		}

		resp, err := a.service.Login(r.Context(), body)

		if err != nil {
			if errors.Is(err, users.ErrUserNotFound) {
				return helpers.NewErrWithStatus(http.StatusUnauthorized, "Invalid credentials. Please check and try again later.", "INVALID_CREDENTIALS")
			}
			if errors.Is(err, ErrInvalidCredentials) {
				return helpers.NewErrWithStatus(http.StatusUnauthorized, "Invalid credentials. Please check and try again.", "INVALID_CREDENTIALS")
			}

			return helpers.NewErrWithStatus(http.StatusInternalServerError, err.Error(), "UNKNOWN_ERROR")
		}

		return helpers.Response(w, "Registration successful", http.StatusOK, resp)
	})
}