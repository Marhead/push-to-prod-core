package schemas

import (
	"time"

	"github.com/google/uuid"
)

type FileResponse struct {
	ID           uuid.UUID `json:"id"`
	ProjectID    uuid.UUID `json:"projectId"`
	OriginalName string    `json:"originalName"`
	ContentType  string    `json:"contentType"`
	Size         int64     `json:"size"`
	SHA256       string    `json:"sha256"`
	DownloadPath string    `json:"downloadPath"`
	UploadedAt   time.Time `json:"uploadedAt"`
}

type FileUploadFailure struct {
	OriginalName string `json:"originalName"`
	Reason       string `json:"reason"`
}

type FileUploadData struct {
	ProjectID uuid.UUID           `json:"projectId"`
	Succeeded []FileResponse      `json:"succeeded"`
	Failed    []FileUploadFailure `json:"failed"`
}

type FileUploadResponse struct {
	Message string         `json:"message"`
	Data    FileUploadData `json:"data"`
}

type FilesListData struct {
	Content    []FileResponse `json:"content"`
	Pagination Pagination     `json:"pagination"`
}

type FilesListResponse struct {
	Message string        `json:"message"`
	Data    FilesListData `json:"data"`
}

type FileQueryParams struct {
	Page     int `form:"page"`
	PageSize int `form:"pagesize"`
}
