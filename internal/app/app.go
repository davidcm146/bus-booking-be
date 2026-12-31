package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/davidcm146/bus-booking-be/configs"
	"github.com/davidcm146/bus-booking-be/internal/infra/database"
	"github.com/davidcm146/bus-booking-be/internal/infra/logger"
	"github.com/davidcm146/bus-booking-be/internal/router"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/davidcm146/bus-booking-be/internal/shared/validator"
	"github.com/davidcm146/bus-booking-be/internal/worker"
	"github.com/gin-gonic/gin"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

// Application is the root struct that owns all long-lived resources.
type Application struct {
	Config  *configs.Config
	DB      *sql.DB
	Gorm    *gorm.DB
	Router  *gin.Engine
	Logger  *slog.Logger
	workers []worker.Worker
}

// New bootstraps the entire application: config → DB → DI container → router.
func New() (*Application, error) {
	cfg := configs.Load()
	if cfg.JWT.Secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	if cfg.App.Environment == "production" || cfg.App.Environment == "staging" {
		if len(cfg.JWT.Secret) < 32 {
			return nil, fmt.Errorf("JWT_SECRET must have at least 32 characters in %s", cfg.App.Environment)
		}
		if cfg.App.MockPayment {
			return nil, fmt.Errorf("PAYMENT_MOCK must be off in %s", cfg.App.Environment)
		}
	}

	log := logger.New(cfg.App.Environment)
	slog.SetDefault(log)

	slog.Info("Connecting to database...")
	i18n.Init()

	sqlDB, err := database.NewPostgres(cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("Postgres connection failed: %w", err)
	}

	gormDB, err := database.NewGorm(sqlDB)
	if err != nil {
		return nil, fmt.Errorf("Gorm initialization failed: %w", err)
	}

	slog.Info("Database connected successfully")

	validator.Setup()

	container := NewContainer(gormDB, cfg)

	r := router.New(container.Handlers(), cfg.JWT.Secret, cfg.App)
	if err := r.SetTrustedProxies(cfg.App.TrustedProxies); err != nil {
		return nil, fmt.Errorf("Set trusted proxies: %w", err)
	}

	return &Application{
		Config:  cfg,
		DB:      sqlDB,
		Gorm:    gormDB,
		Router:  r,
		Logger:  log,
		workers: container.Workers(),
	}, nil
}

// Run serves HTTP and background jobs until ctx is cancelled, then lets
// in-flight requests finish before returning.
func (a *Application) Run(ctx context.Context) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", a.Config.App.Port),
		Handler:           a.Router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		slog.Info("Server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
	g.Go(func() error {
		<-ctx.Done()
		slog.Info("Shutting down server...")
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	})
	for _, w := range a.workers {
		g.Go(func() error {
			w.Run(ctx)
			return nil
		})
	}
	return g.Wait()
}

// Shutdown performs graceful cleanup of resources.
func (a *Application) Shutdown() {
	if a.DB != nil {
		slog.Info("Closing database connection...")
		a.DB.Close()
	}
}
