package users

import "log/slog"

type UserHandler struct {
	service UsersService
	logger  *slog.Logger
}

func NewUserHandler(logger *slog.Logger, service UsersService) *UserHandler {
	handler := &UserHandler{logger: logger, service: service}

	return handler
}


