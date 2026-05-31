package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/gfratmct/not-an-evil-storage/internal/api/handler"
	"github.com/gfratmct/not-an-evil-storage/internal/api/router"
	"github.com/gfratmct/not-an-evil-storage/internal/cache"
	"github.com/gfratmct/not-an-evil-storage/internal/config"
	fileservice "github.com/gfratmct/not-an-evil-storage/internal/services/file"
	vectorservice "github.com/gfratmct/not-an-evil-storage/internal/services/vector"
)

func main() {
	cfg := config.Load()

	redisCache := cache.New(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	ctx := context.Background()
	if err := redisCache.Ping(ctx); err != nil {
		log.Printf("Warning: Redis not available: %v", err)
	}

	// Shared HTTP client: all inter-service calls reuse the same transport.
	httpClient := &http.Client{Timeout: 120 * time.Second}

	files := fileservice.NewClient(cfg.FileServiceURL, httpClient)
	vectors := vectorservice.NewClient(cfg.VectorServiceURL, httpClient)

	fh := handler.NewFileHandler(files, vectors, redisCache)
	vh := handler.NewVectorHandler(vectors, redisCache)

	r := gin.New()
	router.Setup(r, fh, vh, redisCache)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()
	log.Printf("[API Gateway] listening on :%s", cfg.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
