package handlers

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"

	"github.com/dfinite/push-to-prod-core/internal/repositories"
	"github.com/dfinite/push-to-prod-core/internal/schemas"
	"github.com/dfinite/push-to-prod-core/internal/services"
	"github.com/dfinite/push-to-prod-core/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FileHandler struct {
	svc            *services.FileService
	projectRepo    *repositories.ProjectRepository
	maxRequestSize int64
}

func NewFileHandler(svc *services.FileService, projectRepo *repositories.ProjectRepository, maxRequestSize int64) *FileHandler {
	return &FileHandler{
		svc:            svc,
		projectRepo:    projectRepo,
		maxRequestSize: maxRequestSize,
	}
}

// UploadFiles godoc
// @Summary Upload one or more files to a project
// @Tags files
// @Accept multipart/form-data
// @Param projectId path string true "Project ID"
// @Param files formData file true "Files (repeated)"
// @Success 200 {object} schemas.FileUploadResponse
// @Router /api/v1/projects/{projectId}/files [post]
func (h *FileHandler) UploadFiles(c *gin.Context) {
	projectID, err := uuid.Parse(c.Param("projectId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Message: "유효하지 않은 projectId 형식입니다."})
		return
	}

	exists, err := h.projectRepo.Exists(c.Request.Context(), projectID)
	if err != nil {
		slog.Error("project exists check failed", "err", err)
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Message: "프로젝트 조회에 실패했습니다."})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, schemas.APIResponse{Message: "프로젝트를 찾을 수 없습니다."})
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxRequestSize)

	mr, err := c.Request.MultipartReader()
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Message: "multipart 파싱에 실패했습니다."})
		return
	}

	var (
		succeeded = make([]schemas.FileResponse, 0)
		failed    = make([]schemas.FileUploadFailure, 0)
		seenPart  bool
	)

	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				c.JSON(http.StatusRequestEntityTooLarge, schemas.APIResponse{Message: "요청 크기가 한도를 초과했습니다."})
				return
			}
			slog.Error("multipart read failed", "err", err)
			c.JSON(http.StatusBadRequest, schemas.APIResponse{Message: "multipart 파싱에 실패했습니다."})
			return
		}

		if part.FormName() != "files" {
			_ = part.Close()
			continue
		}
		seenPart = true

		original := part.FileName()
		if original == "" {
			_ = part.Close()
			failed = append(failed, schemas.FileUploadFailure{OriginalName: "(unnamed)", Reason: "missing_filename"})
			continue
		}

		resp, uploadErr := h.svc.Upload(c.Request.Context(), projectID, services.UploadInput{
			OriginalName: original,
			ContentType:  part.Header.Get("Content-Type"),
			Reader:       part,
		})
		_ = part.Close()

		if uploadErr != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(uploadErr, &maxBytesErr) {
				c.JSON(http.StatusRequestEntityTooLarge, schemas.APIResponse{Message: "요청 크기가 한도를 초과했습니다."})
				return
			}
			failed = append(failed, schemas.FileUploadFailure{
				OriginalName: original,
				Reason:       reasonFor(uploadErr),
			})
			slog.Warn("upload failed", "file", original, "err", uploadErr)
			continue
		}
		succeeded = append(succeeded, resp)
	}

	if !seenPart {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Message: "files 파트가 비어있습니다."})
		return
	}

	c.JSON(http.StatusOK, schemas.FileUploadResponse{
		Message: "파일 업로드가 완료되었습니다.",
		Data: schemas.FileUploadData{
			ProjectID: projectID,
			Succeeded: succeeded,
			Failed:    failed,
		},
	})
}

func reasonFor(err error) string {
	switch {
	case errors.Is(err, storage.ErrTooLarge):
		return "too_large"
	case errors.Is(err, storage.ErrEmpty):
		return "empty_file"
	case errors.Is(err, services.ErrDBFailed):
		return "db_failed"
	default:
		return "write_failed"
	}
}

// ListFiles godoc
// @Summary List files in a project
// @Tags files
// @Param projectId path string true "Project ID"
// @Param page     query int false "Page (default 1)"
// @Param pagesize query int false "Page size (default 20, max 200)"
// @Success 200 {object} schemas.FilesListResponse
// @Router /api/v1/projects/{projectId}/files [get]
func (h *FileHandler) ListFiles(c *gin.Context) {
	projectID, err := uuid.Parse(c.Param("projectId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Message: "유효하지 않은 projectId 형식입니다."})
		return
	}

	exists, err := h.projectRepo.Exists(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Message: "프로젝트 조회에 실패했습니다."})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, schemas.APIResponse{Message: "프로젝트를 찾을 수 없습니다."})
		return
	}

	var params schemas.FileQueryParams
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Message: "쿼리 파라미터가 올바르지 않습니다."})
		return
	}

	data, err := h.svc.List(c.Request.Context(), projectID, params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Message: "파일 목록 조회에 실패했습니다."})
		return
	}

	c.JSON(http.StatusOK, schemas.FilesListResponse{
		Message: "파일 목록 조회가 완료되었습니다.",
		Data:    data,
	})
}

// Download godoc
// @Summary Download a file's original content
// @Tags files
// @Param fileId path string true "File ID"
// @Success 200 {file} binary
// @Router /api/v1/files/{fileId}/download [get]
func (h *FileHandler) Download(c *gin.Context) {
	fileID, err := uuid.Parse(c.Param("fileId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Message: "유효하지 않은 fileId 형식입니다."})
		return
	}

	file, reader, err := h.svc.OpenForDownload(c.Request.Context(), fileID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, schemas.APIResponse{Message: "파일을 찾을 수 없습니다."})
			return
		}
		slog.Error("download open failed", "err", err)
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Message: "파일 열기에 실패했습니다."})
		return
	}
	defer reader.Close()

	c.Header("Content-Type", file.ContentType)
	c.Header("Content-Length", strconv.FormatInt(file.SizeBytes, 10))
	c.Header("Content-Disposition", fmt.Sprintf(
		`attachment; filename="%s"; filename*=UTF-8''%s`,
		safeASCII(file.OriginalName),
		url.PathEscape(file.OriginalName),
	))

	if _, err := io.Copy(c.Writer, reader); err != nil {
		slog.Error("download copy failed", "err", err)
	}
}

func safeASCII(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r < 0x20 || r > 0x7e || r == '"' || r == '\\' {
			out = append(out, '_')
		} else {
			out = append(out, r)
		}
	}
	return string(out)
}
