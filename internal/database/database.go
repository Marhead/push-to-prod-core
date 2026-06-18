package database

import (
	"fmt"
	"log/slog"

	"github.com/dfinite/push-to-prod-core/internal/config"
	"github.com/dfinite/push-to-prod-core/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DB struct {
	*gorm.DB
}

func New(cfg *config.DatabaseConfig) (*DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	wrapped := &DB{db}

	if cfg.Migrate {
		if err := wrapped.AutoMigrate(&models.Project{}, &models.File{}); err != nil {
			return nil, fmt.Errorf("failed to auto-migrate: %w", err)
		}
		slog.Info("database auto-migration completed")
	}

	slog.Info("database connection established", "host", cfg.Host, "port", cfg.Port, "dbname", cfg.DBName)
	return wrapped, nil
}

func (db *DB) Seed() {
	var count int64
	db.Model(&models.Project{}).Count(&count)
	if count > 0 {
		return
	}
	seeds := []models.Project{
		{Name: "push-to-prod-core", Description: "Core API service for push-to-prod platform", Status: "active"},
		{Name: "darvis-service-core", Description: "Reference service for layered architecture", Status: "active"},
		{Name: "legacy-batch", Description: "Deprecated batch pipeline", Status: "archived"},
	}
	if err := db.Create(&seeds).Error; err != nil {
		slog.Error("seed failed", "err", err)
		return
	}
	slog.Info("seed: projects inserted", "count", len(seeds))
}

func (db *DB) Close() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}
	return sqlDB.Close()
}
