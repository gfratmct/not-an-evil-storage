package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/gfratmct/not-an-evil-storage/internal/config"
	"github.com/gfratmct/not-an-evil-storage/internal/services/file/db"
	fsstore "github.com/gfratmct/not-an-evil-storage/internal/services/file/fs"
	fileshandler "github.com/gfratmct/not-an-evil-storage/internal/services/file/handler"
	"github.com/gfratmct/not-an-evil-storage/internal/services/file/router"
)

func main() {
	cfg := config.Load()
	// Allow a dedicated FILE_PORT env for local development;
	// docker-compose sets PORT directly per service.
	if p := os.Getenv("FILE_PORT"); p != "" {
		cfg.Port = p
	}

	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
		log.Fatalf("create database directory: %v", err)
	}

	database, err := db.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer database.Close()

	storage, err := fsstore.New(cfg.StoragePath)
	if err != nil {
		log.Fatalf("create storage handler: %v", err)
	}

	h := fileshandler.New(database, storage)
	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "file-service"})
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
	log.Printf("[File Service] listening on :%s", cfg.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
