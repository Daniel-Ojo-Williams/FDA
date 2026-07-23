package restaurants

import (
	"log/slog"
	"net/http"

	"github.com/daniel-ojo-williams/FDA/backend/internal/middlewares"
	"github.com/daniel-ojo-williams/FDA/backend/internal/shared"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type module struct {
	Router http.Handler
}

func NewRestaurantModule(db *pgxpool.Pool, logger *slog.Logger, uploader shared.Uploader) module {
	r := chi.NewRouter()

	repo := NewPGRestaurantRepository(db)
	service := NewRestaurantService(repo)
	handler := NewRestaurantHandler(logger, *service)

	r.Get("/{restaurant_id}", handler.FindRestaurantById())
	r.Group(func(r chi.Router) {
		r.Use(middlewares.RoleGuard(shared.RESTAURANT_OWNER))
		r.Post("/", handler.CreateRestaurant())
		r.Get("/me", handler.GetOwnerRestaurant())
		r.Patch("/{restaurant_id}", handler.UpdateRestaurant())
	})

	return module{Router: r}
}
