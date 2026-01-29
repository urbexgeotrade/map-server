package app

import (
	"context"
	"net/http"
	"time"

	"github.com/urbexgeotrade/map-server/internal/config"
	"github.com/urbexgeotrade/map-server/internal/domain/auth"
	"github.com/urbexgeotrade/map-server/internal/observability"
	"github.com/urbexgeotrade/map-server/internal/storage/postgres"
	httptransport "github.com/urbexgeotrade/map-server/internal/transport/http"
	"go.uber.org/zap"
)

type App struct {
	cfg        config.Config
	log        *zap.Logger
	db         *postgres.DB
	metrics    *observability.Metrics
	httpServer *http.Server
	authSvc    *auth.Service
}

func New() *App {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log, err := observability.NewLogger(cfg.AppEnv, cfg.LogLevel)
	if err != nil {
		panic(err)
	}

	metrics := observability.NewMetrics()

	a := &App{
		cfg:     cfg,
		log:     log,
		metrics: metrics,
	}

	// DB will be required starting from step 3
	db, err := postgres.New(context.Background(), cfg.PostgresDSN)
	if err != nil {
		log.Fatal("failed to connect postgres", zap.Error(err))
	}
	a.db = db

	rolesRepo := postgres.NewRolesRepo(db)

	usersRepo := postgres.NewUsersRepo(db)
	refreshRepo := postgres.NewRefreshTokensRepo(db)

	accessTTL := time.Duration(cfg.AccessTTLMin) * time.Minute
	refreshTTL := time.Duration(cfg.RefreshTTLDays) * 24 * time.Hour

	authSvc := auth.NewService(usersRepo, refreshRepo, cfg.JWTSecret, accessTTL, refreshTTL)
	a.authSvc = authSvc

	a.httpServer = httptransport.NewServer(
		cfg.HTTPAddr,
		log,
		a.DBPing,
		a.metrics,
		a.authSvc,
		cfg.JWTSecret,
		rolesRepo,
	)
	return a
}

func (a *App) HTTPServer() *http.Server { return a.httpServer }
func (a *App) Logger() *zap.Logger      { return a.log }
func (a *App) DB() *postgres.DB         { return a.db }
func (a *App) DBPing(ctx context.Context) error {
	return a.db.Pool.Ping(ctx)
}
