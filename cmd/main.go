package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dfinite/push-to-prod-core/internal/config"
	"github.com/dfinite/push-to-prod-core/internal/database"
	"github.com/dfinite/push-to-prod-core/internal/handlers"
	"github.com/dfinite/push-to-prod-core/internal/repositories"
	"github.com/dfinite/push-to-prod-core/internal/routers"
	"github.com/dfinite/push-to-prod-core/internal/services"
	"github.com/dfinite/push-to-prod-core/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func init() {
	var logLevel slog.Level
	if os.Getenv("LOG_LEVEL") == "debug" || os.Getenv("ENV") == "dev" {
		logLevel = slog.LevelDebug
	} else {
		logLevel = slog.LevelInfo
	}
	slog.SetLogLoggerLevel(logLevel)
}

func main() {
	_ = godotenv.Load()

	slog.Info("push-to-prod-core started")

	cfg := config.GetConfig()
	gin.SetMode(cfg.Server.Mode)
	slog.Info("set gin mode", "mode", cfg.Server.Mode)

	db, err := database.New(&cfg.Database)
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("failed to close database connection", "err", err)
		}
	}()
	db.Seed()

	localStore, err := storage.NewLocalStorage(cfg.Upload.Root)
	if err != nil {
		log.Fatalf("failed to initialize storage: %v", err)
	}
	slog.Info("storage initialized", "root", cfg.Upload.Root)

	projectRepo := repositories.NewProjectRepository(db)
	fileRepo := repositories.NewFileRepository(db)

	projectService := services.NewProjectService(projectRepo)
	fileService := services.NewFileService(fileRepo, localStore, cfg.Upload.MaxFileSize)

	projectHandler := handlers.NewProjectHandler(projectService)
	fileHandler := handlers.NewFileHandler(fileService, projectRepo, cfg.Upload.MaxRequestSize)

	h := &routers.Handlers{
		Project: projectHandler,
		File:    fileHandler,
	}

	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())
	routers.Setup(engine, h)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	serverErr := make(chan error, 1)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		slog.Info("server started", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case <-quit:
		slog.Info("received SIGINT or SIGTERM, shutting down gracefully...")
	case err := <-serverErr:
		slog.Error("server error", "err", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("failed to shutdown server gracefully", "err", err)
	}
	slog.Info("server stopped")
}
