package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"github.com/dfinite/push-to-prod-core/internal/models"
	"github.com/dfinite/push-to-prod-core/internal/repositories"
	"github.com/dfinite/push-to-prod-core/internal/schemas"
	"github.com/dfinite/push-to-prod-core/internal/storage"

	"github.com/google/uuid"
)

var ErrDBFailed = errors.New("database insert failed")

type FileService struct {
	fileRepo    *repositories.FileRepository
	store       storage.Storage
	maxFileSize int64
}

func NewFileService(fileRepo *repositories.FileRepository, store storage.Storage, maxFileSize int64) *FileService {
	return &FileService{
		fileRepo:    fileRepo,
		store:       store,
		maxFileSize: maxFileSize,
	}
}

type UploadInput struct {
	OriginalName string
	ContentType  string
	Reader       io.Reader
}

func (s *FileService) Upload(ctx context.Context, projectID uuid.UUID, in UploadInput) (schemas.FileResponse, error) {
	cleanName := filepath.Base(in.OriginalName)
	if cleanName == "" || cleanName == "." || cleanName == "/" {
		cleanName = "unnamed"
	}

	fileID := uuid.New()
	ext := filepath.Ext(cleanName)
	key := fmt.Sprintf("projects/%s/%s%s", projectID, fileID, ext)

	res, err := s.store.Save(ctx, key, in.Reader, s.maxFileSize)
	if err != nil {
		return schemas.FileResponse{}, err
	}

	ct := in.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}

	file := &models.File{
		ID:           fileID,
		ProjectID:    projectID,
		OriginalName: cleanName,
		ContentType:  ct,
		SizeBytes:    res.SizeBytes,
		SHA256:       res.SHA256,
		StoragePath:  key,
		Status:       "uploaded",
	}
	if err := s.fileRepo.Create(ctx, file); err != nil {
		_ = s.store.Delete(ctx, key)
		return schemas.FileResponse{}, fmt.Errorf("%w: %v", ErrDBFailed, err)
	}

	return toFileResponse(file), nil
}

func (s *FileService) List(ctx context.Context, projectID uuid.UUID, params schemas.FileQueryParams) (schemas.FilesListData, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 200 {
		params.PageSize = 20
	}

	files, total, err := s.fileRepo.ListByProject(ctx, projectID, params.Page, params.PageSize)
	if err != nil {
		return schemas.FilesListData{}, err
	}

	content := make([]schemas.FileResponse, 0, len(files))
	for i := range files {
		content = append(content, toFileResponse(&files[i]))
	}

	totalPages := int(total) / params.PageSize
	if int(total)%params.PageSize != 0 {
		totalPages++
	}

	return schemas.FilesListData{
		Content: content,
		Pagination: schemas.Pagination{
			CurrentPage:   params.Page,
			ContentLength: len(content),
			TotalPages:    totalPages,
			TotalLength:   total,
		},
	}, nil
}

func (s *FileService) OpenForDownload(ctx context.Context, fileID uuid.UUID) (*models.File, io.ReadCloser, error) {
	file, err := s.fileRepo.GetByID(ctx, fileID)
	if err != nil {
		return nil, nil, err
	}
	rc, err := s.store.Open(ctx, file.StoragePath)
	if err != nil {
		return nil, nil, err
	}
	return file, rc, nil
}

func toFileResponse(f *models.File) schemas.FileResponse {
	return schemas.FileResponse{
		ID:           f.ID,
		ProjectID:    f.ProjectID,
		OriginalName: f.OriginalName,
		ContentType:  f.ContentType,
		Size:         f.SizeBytes,
		SHA256:       f.SHA256,
		DownloadPath: fmt.Sprintf("/api/v1/files/%s/download", f.ID),
		UploadedAt:   f.UploadedAt,
	}
}
