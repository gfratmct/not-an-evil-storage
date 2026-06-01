package router

import (
	"github.com/gin-gonic/gin"

	"github.com/gfratmct/not-an-evil-storage/internal/services/file/handler"
)

func Setup(r *gin.Engine, h *handler.Handler) {
	v1 := r.Group("/v1")
	files := v1.Group("/files")
	{
		files.POST("/upload", h.Upload)
		files.GET("", h.List)
		files.GET("/search", h.Search)
		files.GET("/pending", h.ListPending)
		files.GET("/:id", h.GetByID)
		files.GET("/:id/download", h.Download)
		files.GET("/:id/content", h.GetContent)
		files.GET("/:id/base64", h.GetBase64)
		files.GET("/:id/frame", h.GetVideoFrame)
		files.DELETE("/:id", h.Delete)
		files.PATCH("/:id/indexed", h.SetIndexed)
	}
}
