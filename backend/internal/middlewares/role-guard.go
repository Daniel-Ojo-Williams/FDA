package middlewares

import (
	"net/http"
	"slices"

	"github.com/daniel-ojo-williams/FDA/backend/internal/helpers"
	"github.com/daniel-ojo-williams/FDA/backend/internal/modules/users"
	"github.com/daniel-ojo-williams/FDA/backend/internal/shared"
)

func RoleGuard(allowedRoles ...users.UserRole) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			jwtPayload, ok := r.Context().Value(shared.JwtPayload{}).(shared.JwtPayload)
			if !ok {
				err := helpers.ErrorResponse(w, "Authentication is required. Please login.", http.StatusUnauthorized, "MISSING_TOKEN")
				if err != nil {
					http.Error(w, "Something went wrong", http.StatusInternalServerError)
				}
				return
			}
			allowed := slices.Contains(allowedRoles, jwtPayload.Role)
			if !allowed {
				err := helpers.ErrorResponse(w, "Access Denied", http.StatusForbidden, "ROLE_NOT_ALLOWED")
				if err != nil {
					http.Error(w, "Something went wrong", http.StatusInternalServerError)
				}
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}