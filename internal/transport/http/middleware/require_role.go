package middleware

import (
	"context"
	"net/http"

	"go.uber.org/zap"
)

type RolesRepo interface {
	HasRole(ctx context.Context, userID int64, roleCode string) (bool, error)
	HasAnyRole(ctx context.Context, userID int64, roleCodes []string) (bool, error)
}

func RequireRole(repo RolesRepo, log *zap.Logger, role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := UserIDFromContext(r.Context())
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			has, err := repo.HasRole(r.Context(), userID, role)
			if err != nil {
				if log != nil {
					log.Error("role check failed", zap.Error(err))
				}
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}

			if !has {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func RequireAnyRole(repo RolesRepo, log *zap.Logger, roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := UserIDFromContext(r.Context())
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			has, err := repo.HasAnyRole(r.Context(), userID, roles)
			if err != nil {
				if log != nil {
					log.Error("role check failed", zap.Error(err))
				}
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}

			if !has {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
