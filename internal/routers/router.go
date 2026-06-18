package routers

import (
	"github.com/dfinite/push-to-prod-core/internal/handlers"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Project *handlers.ProjectHandler
	File    *handlers.FileHandler
}

func Setup(r *gin.Engine, h *Handlers) {
	RegisterHealthRoutes(r)

	v1 := r.Group("/api/v1")
	{
		RegisterProjectRoutes(v1, h.Project)
		RegisterFileRoutes(v1, h.File)
	}
}
