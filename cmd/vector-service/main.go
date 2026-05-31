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

	"github.com/gfratmct/not-an-evil-storage/internal/config"
	"github.com/gfratmct/not-an-evil-storage/internal/services/vector/chroma"
	vectorshandler "github.com/gfratmct/not-an-evil-storage/internal/services/vector/handler"
	"github.com/gfratmct/not-an-evil-storage/internal/services/vector/ollama"
	"github.com/gfratmct/not-an-evil-storage/internal/services/vector/router"
)

func main() {
	cfg := config.Load()
	// Allow a dedicated VECTOR_PORT env for local development;
	// docker-compose sets PORT directly per service.
	if p := os.Getenv("VECTOR_PORT"); p != "" {
		cfg.Port = p
	}

	ctx := context.Background()
	chromaClient := chroma.New(cfg.ChromaURL, cfg.ChromaCollection)
	if err := chromaClient.EnsureCollection(ctx); err != nil {
		log.Printf("Warning: Chroma collection not ready: %v", err)
	}
	if err := chromaClient.GetCollection(ctx); err != nil {
		log.Printf("Warning: Chroma health check failed: %v", err)
	}

	ollamaClient := ollama.New(cfg.OllamaURL, cfg.OllamaEmbedModel, cfg.OllamaLLMModel, cfg.OllamaVisionModel)
	if err := ollamaClient.Ping(ctx); err != nil {
		log.Printf("Warning: Ollama not available: %v", err)
	}

	h := vectorshandler.New(chromaClient, ollamaClient)
	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "vector-service"})
	})
	router.Setup(r, h)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()
	log.Printf("[Vector Service] listening on :%s", cfg.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
