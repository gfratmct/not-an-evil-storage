package router

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/gfratmct/not-an-evil-storage/internal/api/handler"
	"github.com/gfratmct/not-an-evil-storage/internal/api/middleware"
	"github.com/gfratmct/not-an-evil-storage/internal/cache"
)

func Setup(r *gin.Engine, fh *handler.FileHandler, vh *handler.VectorHandler, c *cache.Cache) {
	r.Use(middleware.Logger())
	r.Use(gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "api-gateway"})
	})

	v1 := r.Group("/v1")

	v1.POST("/files/upload", fh.Upload)
	v1.GET("/files/*path", middleware.CacheResponse(c, 30*time.Second), fh.Proxy())
	v1.DELETE("/files/*path", fh.Proxy())
	v1.PATCH("/files/*path", fh.Proxy())

	v1.GET("/vectors/*path", middleware.CacheResponse(c, 60*time.Second), vh.Proxy())
	v1.POST("/vectors/*path", vh.Proxy())
	v1.DELETE("/vectors/*path", vh.Proxy())
}
