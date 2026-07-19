package users

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type module struct {
	Router  http.Handler
	Service UsersService
}

func NewUsersModule(logger *slog.Logger, db *pgxpool.Pool) module {
	r := chi.NewRouter()
	repo := NewPGUserRepository(db)
	service := NewUserService(repo)
	handler := NewUserHandler(logger, service)

	r.Get("/me", handler.GetProfile())
	return module{Router: r, Service: service}
}
