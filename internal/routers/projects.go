package routers

import (
	"github.com/dfinite/push-to-prod-core/internal/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterProjectRoutes(r *gin.RouterGroup, h *handlers.ProjectHandler) {
	projects := r.Group("/projects")
	{
		projects.GET("", h.GetProjects) // GET /api/v1/projects
	}
}
