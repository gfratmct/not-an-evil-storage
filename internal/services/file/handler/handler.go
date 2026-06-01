package handler

import (
	"bytes"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/gfratmct/not-an-evil-storage/internal/services/file/db"
	fsstore "github.com/gfratmct/not-an-evil-storage/internal/services/file/fs"
)

type Handler struct {
	db *db.DB
	fs *fsstore.Handler
}

func New(database *db.DB, fsHandler *fsstore.Handler) *Handler {
	return &Handler{db: database, fs: fsHandler}
}

func (h *Handler) Upload(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	opened, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open upload"})
		return
	}
	defer opened.Close()

	head := make([]byte, 512)
	readBytes, readErr := opened.Read(head)
	if readErr != nil && !errors.Is(readErr, io.EOF) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to inspect upload"})
		return
	}

	contentType := fileHeader.Header.Get("Content-Type")
	detectedType := http.DetectContentType(head[:readBytes])
	if contentType == "" {
		contentType = detectedType
	}

	id := uuid.NewString()
	reader := io.MultiReader(bytes.NewReader(head[:readBytes]), opened)
	path, size, err := h.fs.Save(id, fileHeader.Filename, reader)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	now := time.Now().UTC()
	record := &db.File{
		ID:          id,
		Name:        fileHeader.Filename,
		Path:        path,
		Size:        size,
		ContentType: contentType,
		MimeType:    detectedType,
		Indexed:     false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := h.db.Insert(record); err != nil {
		_ = h.fs.Delete(path)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to persist metadata"})
		return
	}

	c.JSON(http.StatusCreated, record)
}

func (h *Handler) List(c *gin.Context) {
	limit := parseQueryInt(c.DefaultQuery("limit", "20"), 20)
	offset := parseQueryInt(c.DefaultQuery("offset", "0"), 0)
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	files, total, err := h.db.List(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list files"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"files":  files,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

func (h *Handler) GetByID(c *gin.Context) {
	file, err := h.db.GetByID(c.Param("id"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get file"})
		return
	}

	c.JSON(http.StatusOK, file)
}

func (h *Handler) Download(c *gin.Context) {
	file, err := h.db.GetByID(c.Param("id"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get file"})
		return
	}

	c.FileAttachment(file.Path, file.Name)
}

func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	file, err := h.db.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get file"})
		return
	}

	if err := h.fs.Delete(file.Path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete file from storage"})
		return
	}

	if err := h.db.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete file metadata"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted", "id": id})
}

func (h *Handler) Search(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusOK, gin.H{"results": []*db.File{}})
		return
	}

	results, err := h.db.Search(query, 20)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to search files"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"results": results})
}

func (h *Handler) GetContent(c *gin.Context) {
	file, err := h.db.GetByID(c.Param("id"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get file"})
		return
	}

	content, err := h.fs.ReadText(file.Path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read file content"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":      file.ID,
		"name":    file.Name,
		"content": content,
	})
}

func (h *Handler) SetIndexed(c *gin.Context) {
	var payload struct {
		Indexed bool `json:"indexed"`
	}

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if err := h.db.SetIndexed(c.Param("id"), payload.Indexed); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update indexed status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": c.Param("id"), "indexed": payload.Indexed})
}

// ListPending returns all files that have not yet been indexed.
func (h *Handler) ListPending(c *gin.Context) {
	files, err := h.db.ListPending()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list pending files"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"files": files})
}

func parseQueryInt(value string, fallback int) int {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

// GetBase64 returns the raw file content encoded as base64.
// Used by the API gateway to forward image data to the vector service for captioning.
func (h *Handler) GetBase64(c *gin.Context) {
	file, err := h.db.GetByID(c.Param("id"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get file"})
		return
	}

	b64, err := h.fs.ReadAsBase64(file.Path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encode file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":        file.ID,
		"name":      file.Name,
		"mime_type": file.MimeType,
		"data":      b64,
	})
}

// GetVideoFrame extracts a representative frame from a video file and returns it
// as base64-encoded JPEG. Requires ffmpeg to be installed on the host.
func (h *Handler) GetVideoFrame(c *gin.Context) {
	file, err := h.db.GetByID(c.Param("id"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get file"})
		return
	}

	b64, err := h.fs.ExtractVideoFrame(file.Path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to extract video frame: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":        file.ID,
		"name":      file.Name,
		"mime_type": "image/jpeg",
		"data":      b64,
	})
}
