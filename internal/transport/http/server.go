package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"

	"github.com/urbexgeotrade/map-server/internal/domain/auth"
	"github.com/urbexgeotrade/map-server/internal/observability"
	"github.com/urbexgeotrade/map-server/internal/storage/postgres"
	"github.com/urbexgeotrade/map-server/internal/transport/http/handler"
	appmw "github.com/urbexgeotrade/map-server/internal/transport/http/middleware"
)

func NewServer(addr string, log *zap.Logger, dbPing func(context.Context) error, metrics *observability.Metrics, authSvc *auth.Service, jwtSecret string,
	rolesRepo *postgres.RolesRepo) *http.Server {

	r := chi.NewRouter()

	// base
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)

	// our logging
	if log != nil {
		r.Use(appmw.RequestLogger(log))
	}

	if metrics != nil {
		r.Use(appmw.Metrics(metrics))
		r.Handle("/metrics", metrics.Handler())
	}

	health := handler.NewHealthHandler(dbPing)
	health.Register(r)

	if authSvc != nil {
		handler.NewAuthHandler(authSvc).Register(r)
	}

	r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("pong"))
	})

	// protected group
	r.Route("/api", func(r chi.Router) {
		r.Use(appmw.AuthJWT(jwtSecret))

		// example: only authorized
		r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
			userID, _ := appmw.UserIDFromContext(r.Context())
			w.Write([]byte(fmt.Sprintf("user_id=%d", userID)))
		})

		// example: only owner
		r.With(appmw.RequireRole(rolesRepo, log, "owner")).Get("/owner-area", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("owner ok"))
		})

		// example: owner or admin
		r.With(appmw.RequireAnyRole(rolesRepo, log, "owner", "admin")).Get("/admin-or-owner", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("admin/owner ok"))
		})
	})

	return &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
