package schemas

import (
	"time"

	"github.com/google/uuid"
)

type ProjectResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type ProjectsData struct {
	Content    []ProjectResponse `json:"content"`
	Pagination Pagination        `json:"pagination"`
}

type ProjectsSuccessResponse struct {
	Message string       `json:"message"`
	Data    ProjectsData `json:"data"`
}

type ProjectQueryParams struct {
	Status   string `form:"status"`
	Page     int    `form:"page"`
	PageSize int    `form:"pagesize"`
}
