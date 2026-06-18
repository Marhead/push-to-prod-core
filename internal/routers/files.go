package routers

import (
	"github.com/dfinite/push-to-prod-core/internal/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterFileRoutes(r *gin.RouterGroup, h *handlers.FileHandler) {
	projectFiles := r.Group("/projects/:projectId/files")
	{
		projectFiles.POST("", h.UploadFiles)
		projectFiles.GET("", h.ListFiles)
	}
	files := r.Group("/files/:fileId")
	{
		files.GET("/download", h.Download)
	}
}
