package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/daniel-ojo-williams/FDA/backend/internal/config"
	"github.com/daniel-ojo-williams/FDA/backend/internal/helpers"
	"github.com/daniel-ojo-williams/FDA/backend/internal/middlewares"
	"github.com/daniel-ojo-williams/FDA/backend/internal/modules/auth"
	"github.com/daniel-ojo-williams/FDA/backend/internal/modules/restaurants"
	"github.com/daniel-ojo-williams/FDA/backend/internal/modules/users"
	"github.com/daniel-ojo-williams/FDA/backend/internal/shared"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	db            *pgxpool.Pool
	config        *config.Config
	logger        *slog.Logger
	mediaUploader shared.Uploader
	tokenManager  shared.TokenManager
}

func NewServer(db *pgxpool.Pool, config *config.Config, logger *slog.Logger, mediaUploader shared.Uploader, tokenManager shared.TokenManager) *Server {
	return &Server{
		db:            db,
		config:        config,
		logger:        logger,
		mediaUploader: mediaUploader,
		tokenManager:  tokenManager,
	}
}

type HealthCheckResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

func (s *Server) Start(ctx context.Context) error {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			helpers.Encode(w, http.StatusOK, HealthCheckResponse{
				Status:    "ok",
				Timestamp: time.Now(),
			})
		})

		userMod := users.NewUsersModule(s.logger, s.db)
		authMod := auth.NewAuthModule(s.logger, userMod.Service, s.tokenManager)
		restaurantMod := restaurants.NewRestaurantModule(s.db, s.logger, s.mediaUploader)
		r.Mount("/auth", authMod.Router)
		r.Post("/upload-signature", helpers.Handler(s.logger, "UploadSignature", func(w http.ResponseWriter, r *http.Request) error {
			var b shared.UploadSignatureRequest
			helpers.DecodeJSONBody(w, r, &b)

			res, err := s.mediaUploader.GenerateUploadSignature(r.Context(), b)
			if err != nil {
				return helpers.NewErrWithStatus(http.StatusInternalServerError, err.Error(), "UNKNOWN_ERROR")
			}
			return helpers.Response(w, "Signature created successfully", http.StatusOK, &res)
		}))
		r = r.With(middlewares.AuthGuard(s.tokenManager))
		r.Mount("/users", userMod.Router)
		r.Mount("/restaurants", restaurantMod.Router)

	})

	httpServer := &http.Server{
		Addr:    s.config.PORT,
		Handler: r,
	}

	serverStartErrChan := make(chan error)

	go func() {
		s.logger.Info("Starting server on", "port", s.config.PORT)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverStartErrChan <- err
		}
	}()

	select {
	case <-ctx.Done():
		shutDownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := httpServer.Shutdown(shutDownCtx); err != nil {
			s.logger.Error("Error shutting down", "error", err)
		}
	case startErr := <-serverStartErrChan:
		return startErr
	}
	return nil
}
