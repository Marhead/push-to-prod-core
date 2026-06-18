package handlers

import (
	"net/http"

	"github.com/dfinite/push-to-prod-core/internal/schemas"
	"github.com/dfinite/push-to-prod-core/internal/services"

	"github.com/gin-gonic/gin"
)

type ProjectHandler struct {
	svc *services.ProjectService
}

func NewProjectHandler(svc *services.ProjectService) *ProjectHandler {
	return &ProjectHandler{svc: svc}
}

// GetProjects godoc
// @Summary List projects
// @Tags projects
// @Param status   query string false "Filter by status (active|archived)"
// @Param page     query int    false "Page number (default 1)"
// @Param pagesize query int    false "Page size (default 20, max 200)"
// @Success 200 {object} schemas.ProjectsSuccessResponse
// @Router /api/v1/projects [get]
func (h *ProjectHandler) GetProjects(c *gin.Context) {
	var params schemas.ProjectQueryParams
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Message: "쿼리 파라미터가 올바르지 않습니다."})
		return
	}

	data, err := h.svc.List(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Message: "프로젝트 목록 조회에 실패했습니다."})
		return
	}

	c.JSON(http.StatusOK, schemas.ProjectsSuccessResponse{
		Message: "프로젝트 목록 조회가 완료되었습니다.",
		Data:    data,
	})
}
