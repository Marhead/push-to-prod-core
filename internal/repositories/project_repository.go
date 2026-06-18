package repositories

import (
	"context"

	"github.com/dfinite/push-to-prod-core/internal/database"
	"github.com/dfinite/push-to-prod-core/internal/models"

	"github.com/google/uuid"
)

type ProjectRepository struct {
	db *database.DB
}

func NewProjectRepository(db *database.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

type ListFilter struct {
	Status   string
	Page     int
	PageSize int
}

func (r *ProjectRepository) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.Project{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *ProjectRepository) List(ctx context.Context, f ListFilter) ([]models.Project, int64, error) {
	var (
		projects []models.Project
		total    int64
	)

	query := r.db.WithContext(ctx).Model(&models.Project{})
	if f.Status != "" {
		query = query.Where("status = ?", f.Status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (f.Page - 1) * f.PageSize
	if err := query.Order("created_at DESC").
		Limit(f.PageSize).
		Offset(offset).
		Find(&projects).Error; err != nil {
		return nil, 0, err
	}
	return projects, total, nil
}
