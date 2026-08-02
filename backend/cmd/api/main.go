package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ismailahmed/daily-doodle-backend/internal/config"
	"github.com/ismailahmed/daily-doodle-backend/internal/db"
	"github.com/ismailahmed/daily-doodle-backend/internal/handlers"
	"github.com/ismailahmed/daily-doodle-backend/internal/httpserver"
	"github.com/ismailahmed/daily-doodle-backend/internal/service"
	"github.com/ismailahmed/daily-doodle-backend/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}

	if cfg.AppEnv == "production" {
		slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	}

	if cfg.AutoMigrate {
		if err := db.Migrate(cfg.DatabaseURL, migrations.FS); err != nil {
			slog.Error("run migrations", "error", err)
			os.Exit(1)
		}
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg)
	if err != nil {
		slog.Error("connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	authSvc := service.NewAuthService(pool, cfg)
	doodleSvc := service.NewDoodleService(pool, authSvc)

	h := &httpserver.Handlers{
		Auth:   handlers.NewAuthHandler(authSvc),
		Doodle: handlers.NewDoodleHandler(doodleSvc),
	}

	app := httpserver.New(cfg)
	httpserver.RegisterRoutes(app, h, cfg.JWTSecret)

	go func() {
		slog.Info("starting server", "port", cfg.HTTPPort, "env", cfg.AppEnv)
		if err := app.Listen(":" + cfg.HTTPPort); err != nil {
			slog.Error("server stopped", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
	}
}
