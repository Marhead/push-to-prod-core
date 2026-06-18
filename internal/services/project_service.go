package services

import (
	"context"

	"github.com/dfinite/push-to-prod-core/internal/repositories"
	"github.com/dfinite/push-to-prod-core/internal/schemas"
)

type ProjectService struct {
	repo *repositories.ProjectRepository
}

func NewProjectService(repo *repositories.ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

func (s *ProjectService) List(ctx context.Context, params schemas.ProjectQueryParams) (schemas.ProjectsData, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 200 {
		params.PageSize = 20
	}

	projects, total, err := s.repo.List(ctx, repositories.ListFilter{
		Status:   params.Status,
		Page:     params.Page,
		PageSize: params.PageSize,
	})
	if err != nil {
		return schemas.ProjectsData{}, err
	}

	content := make([]schemas.ProjectResponse, 0, len(projects))
	for _, p := range projects {
		content = append(content, schemas.ProjectResponse{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
			Status:      p.Status,
			CreatedAt:   p.CreatedAt,
			UpdatedAt:   p.UpdatedAt,
		})
	}

	totalPages := int(total) / params.PageSize
	if int(total)%params.PageSize != 0 {
		totalPages++
	}

	return schemas.ProjectsData{
		Content: content,
		Pagination: schemas.Pagination{
			CurrentPage:   params.Page,
			ContentLength: len(content),
			TotalPages:    totalPages,
			TotalLength:   total,
		},
	}, nil
}
