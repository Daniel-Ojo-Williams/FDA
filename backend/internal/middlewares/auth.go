package middlewares

import (
	"context"
	"net/http"
	"strings"

	"github.com/daniel-ojo-williams/FDA/backend/internal/helpers"
	"github.com/daniel-ojo-williams/FDA/backend/internal/shared"
)

type Middleware func(next http.Handler) http.Handler

func AuthGuard(tokenManager shared.TokenManager) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				err := helpers.ErrorResponse(w, "Authentication required. Please login", http.StatusUnauthorized, "MISSING_AUTH_HEADER")
				if err != nil {
					http.Error(w, "Something went wrong", http.StatusInternalServerError)
				}
				return
			}

			authParts := strings.Split(authHeader, " ")
			if len(authParts) != 2 {
				err := helpers.ErrorResponse(w, "Authentication required. Please login", http.StatusUnauthorized, "INVALID_TOKEN")
				if err != nil {
					http.Error(w, "Something went wrong", http.StatusInternalServerError)
				}
				return
			}
			tokenString := authParts[1]
			payload, err := tokenManager.VerifyToken(tokenString)
			if err != nil {
				err := helpers.ErrorResponse(w, "Session expired. Please login", http.StatusUnauthorized, "INVALID_OR_EXPIRED_TOKEN")
				if err != nil {
					http.Error(w, "Something went wrong", http.StatusInternalServerError)
				}
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), shared.JwtPayload{}, payload))

			next.ServeHTTP(w, r)
		})
	}
}
