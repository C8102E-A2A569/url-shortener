package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"url-shortener/internal/config"
	"url-shortener/internal/handler"
	"url-shortener/internal/service"
	"url-shortener/internal/storage"
	memorystorage "url-shortener/internal/storage/memory"
	pgstorage "url-shortener/internal/storage/postgres"
)

func main() {
	cfg := config.MustLoad()

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(log)

	store, err := newStorage(cfg)
	if err != nil {
		log.Error("failed to initialise storage", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	svc := service.New(store)
	h := handler.New(svc, cfg.BaseURL)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      h.Router(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info("server started", "port", cfg.Port, "storage", cfg.StorageType)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("listen failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server shutdown error", "error", err)
	}

	log.Info("server stopped")
}

func newStorage(cfg *config.Config) (storage.Storage, error) {
	switch cfg.StorageType {
	case "memory":
		slog.Info("using in-memory storage")
		return memorystorage.New(), nil
	case "postgres":
		slog.Info("using PostgreSQL storage")
		return pgstorage.New(context.Background(), cfg.DatabaseDSN)
	default:
		return nil, fmt.Errorf("unknown storage type: %q", cfg.StorageType)
	}
}
