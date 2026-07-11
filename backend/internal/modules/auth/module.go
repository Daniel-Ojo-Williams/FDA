package auth

import (
	"log/slog"
	"net/http"

	"github.com/daniel-ojo-williams/FDA/backend/internal/modules/users"
	"github.com/daniel-ojo-williams/FDA/backend/internal/shared"
	"github.com/go-chi/chi/v5"
)

type Module struct {
	Router http.Handler
}

func NewAuthModule(s *slog.Logger, usersService users.UsersService, tokenManager shared.TokenManager) Module {
	r := chi.NewRouter()

	service := NewAuthService(usersService, tokenManager)
	handler := NewAuthHandler(s, service)

	r.Post("/login", handler.Login())
	r.Post("/register", handler.Register())

	return Module{Router: r}
}
