package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"repotif/internal/config"
	"repotif/internal/handler"
	"repotif/internal/repository/db"
	"repotif/internal/repository/postgres"
	"repotif/internal/security"
	"repotif/internal/service"
	"repotif/internal/storage"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application_failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	setupLogger(cfg.AppEnv)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer pool.Close()

	pingCtx, cancelPing := context.WithTimeout(ctx, 5*time.Second)
	defer cancelPing()
	if err := pool.Ping(pingCtx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	jwtMgr, err := security.NewJWTManager(cfg.JWTSecret, cfg.AccessTokenTTL())
	if err != nil {
		return fmt.Errorf("init jwt manager: %w", err)
	}

	store, err := storage.NewLocalStorage(cfg.StorageDir)
	if err != nil {
		return fmt.Errorf("init local storage: %w", err)
	}

	queries := db.New(pool)
	authRepo := postgres.NewAuthRepository(queries)
	adminRepo := postgres.NewAdminRepository(queries)
	catalogRepo := postgres.NewCatalogRepository(queries)

	authSvc := service.NewAuthService(authRepo, jwtMgr, cfg.RefreshTokenTTL())
	adminSvc := service.NewAdminService(adminRepo)
	fileSvc := service.NewFileService(catalogRepo, store, cfg.MaxUploadThesisEbookMB, cfg.MaxUploadDefaultMB)
	catalogSvc := service.NewCatalogService(catalogRepo, adminRepo, fileSvc)

	router := handler.NewRouter(handler.RouterDeps{
		AllowedOrigins:     cfg.CORSAllowedOrigins,
		JWTManager:         jwtMgr,
		AuthService:        authSvc,
		AdminService:       adminSvc,
		CatalogService:     catalogSvc,
		FileService:        fileSvc,
		MaxThesisEbookMB:   cfg.MaxUploadThesisEbookMB,
		MaxDefaultUploadMB: cfg.MaxUploadDefaultMB,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server_starting", "port", cfg.AppPort, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("listen and serve: %w", err)
			return
		}
		errCh <- nil
	}()

	select {
	case serveErr := <-errCh:
		return serveErr
	case <-ctx.Done():
		slog.Info("server_shutting_down")
		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShutdown()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		return <-errCh
	}
}

func setupLogger(appEnv string) {
	var h slog.Handler
	if appEnv == "production" {
		h = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	} else {
		h = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	}
	slog.SetDefault(slog.New(h))
}
