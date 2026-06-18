package repositories

import (
	"context"

	"github.com/dfinite/push-to-prod-core/internal/database"
	"github.com/dfinite/push-to-prod-core/internal/models"

	"github.com/google/uuid"
)

type FileRepository struct {
	db *database.DB
}

func NewFileRepository(db *database.DB) *FileRepository {
	return &FileRepository{db: db}
}

func (r *FileRepository) Create(ctx context.Context, f *models.File) error {
	return r.db.WithContext(ctx).Create(f).Error
}

func (r *FileRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.File, error) {
	var f models.File
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&f).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FileRepository) ListByProject(ctx context.Context, projectID uuid.UUID, page, pageSize int) ([]models.File, int64, error) {
	var (
		files []models.File
		total int64
	)

	q := r.db.WithContext(ctx).Model(&models.File{}).Where("project_id = ?", projectID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := q.Order("uploaded_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&files).Error; err != nil {
		return nil, 0, err
	}
	return files, total, nil
}
