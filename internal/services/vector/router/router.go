package router

import (
	"github.com/gin-gonic/gin"

	"github.com/gfratmct/not-an-evil-storage/internal/services/vector/handler"
)

func Setup(r *gin.Engine, h *handler.Handler) {
	v1 := r.Group("/v1")
	vectors := v1.Group("/vectors")
	{
		vectors.POST("/index", h.Index)
		vectors.POST("/index-media", h.IndexMedia)
		vectors.GET("/search", h.Search)
		vectors.POST("/ask", h.Ask)
		vectors.GET("/document/:id", h.GetByDocument)
		vectors.DELETE("/document/:id", h.DeleteByDocument)
	}
}
