package handler

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/gfratmct/not-an-evil-storage/internal/cache"
	fileservice "github.com/gfratmct/not-an-evil-storage/internal/services/file"
	vectorservice "github.com/gfratmct/not-an-evil-storage/internal/services/vector"
)

// FileHandler handles upload orchestration at the gateway layer.
// All inter-service communication is delegated to the typed clients.
type FileHandler struct {
	files   *fileservice.Client
	vectors *vectorservice.Client
	cache   *cache.Cache
}

// NewFileHandler creates a FileHandler wired to the provided service clients.
func NewFileHandler(files *fileservice.Client, vectors *vectorservice.Client, c *cache.Cache) *FileHandler {
	return &FileHandler{files: files, vectors: vectors, cache: c}
}

// Upload forwards the multipart request to the file service, then triggers
// background indexing based on the uploaded file's MIME type.
func (h *FileHandler) Upload(c *gin.Context) {
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read upload body"})
		return
	}

	result, err := h.files.Upload(c.Request.Context(), bodyBytes, c.Request.Header)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "file service unavailable"})
		return
	}

	if result.StatusCode == http.StatusCreated && result.ID != "" {
		h.indexUploadedFile(c, result.ID)
	}

	c.Data(result.StatusCode, contentTypeOf(result.RawBody), result.RawBody)
}

// ReindexFile re-triggers the indexing pipeline for a specific file regardless
// of its current indexed status. Returns immediately; indexing runs in the background.
func (h *FileHandler) ReindexFile(c *gin.Context) {
	fileID := c.Param("id")
	if fileID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	// Reset indexed flag so callers can track progress.
	if err := h.files.SetIndexed(c.Request.Context(), fileID, false); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to reset indexed flag"})
		return
	}

	h.indexUploadedFile(c, fileID)
	c.JSON(http.StatusAccepted, gin.H{"queued": fileID})
}

// ReindexPending fetches all un-indexed files from the file service and
// re-triggers the appropriate indexing pipeline for each one in the background.
// Returns immediately with the list of file IDs that were queued.
func (h *FileHandler) ReindexPending(c *gin.Context) {
	pending, err := h.files.ListPending(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to list pending files"})
		return
	}

	queued := make([]string, 0, len(pending))
	for _, f := range pending {
		h.indexUploadedFile(c, f.ID)
		queued = append(queued, f.ID)
	}

	c.JSON(http.StatusOK, gin.H{"queued": queued, "count": len(queued)})
}

// Proxy returns a handler that reverse-proxies all other file-service routes.
func (h *FileHandler) Proxy() gin.HandlerFunc {
	target, _ := url.Parse(h.files.BaseURL())
	proxy := httputil.NewSingleHostReverseProxy(target)
	original := proxy.Director
	proxy.Director = func(req *http.Request) {
		original(req)
		req.URL.Path = cleanPath(req.URL.Path)
		req.Host = target.Host
	}
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":"file service unavailable"}`))
	}
	return func(c *gin.Context) { proxy.ServeHTTP(c.Writer, c.Request) }
}

// indexUploadedFile fetches the file's MIME type and routes it to the
// appropriate indexing pipeline (text, image, or video).
func (h *FileHandler) indexUploadedFile(c *gin.Context, fileID string) {
	meta, err := h.files.GetMeta(c.Request.Context(), fileID)
	if err != nil {
		log.Printf("[indexUploadedFile] failed to get meta for %s: %v", fileID, err)
		return
	}

	mime := strings.ToLower(meta.MimeType)
	switch {
	case strings.HasPrefix(mime, "image/"):
		h.indexImage(c, fileID, meta.Name, meta.MimeType)
	case strings.HasPrefix(mime, "video/"):
		h.indexVideo(c, fileID, meta.Name, meta.MimeType)
	default:
		h.indexText(c, fileID)
	}
}

// indexText extracts plain-text content and stores embeddings in ChromaDB.
// Content is fetched synchronously (fast), then chunking+embedding runs in the
// background so the upload response is not blocked by slow CPU inference.
func (h *FileHandler) indexText(c *gin.Context, fileID string) {
	content, err := h.files.GetTextContent(c.Request.Context(), fileID)
	if err != nil {
		log.Printf("[indexText] failed to get content for %s: %v", fileID, err)
		return
	}
	if strings.TrimSpace(content.Content) == "" {
		return
	}

	docID := content.ID
	fileName := content.Name
	text := content.Content

	go func() {
		ctx := context.Background()
		if err := h.vectors.IndexText(ctx, vectorservice.IndexTextRequest{
			DocumentID: docID,
			FileName:   fileName,
			Content:    text,
		}); err != nil {
			log.Printf("[indexText] failed to index %s: %v", fileID, err)
			return
		}
		if err := h.files.SetIndexed(ctx, fileID, true); err != nil {
			log.Printf("[indexText] failed to mark %s as indexed: %v", fileID, err)
		}
	}()
}

// indexImage encodes the image as base64 and sends it for vision captioning.
// Runs in the background so the upload response is not blocked by slow inference.
func (h *FileHandler) indexImage(c *gin.Context, fileID, fileName, mimeType string) {
	data, err := h.files.GetBase64(c.Request.Context(), fileID)
	if err != nil {
		log.Printf("[indexImage] failed to get base64 for %s: %v", fileID, err)
		return
	}
	if data.Data == "" {
		return
	}

	resolvedMime := mimeType
	if data.MimeType != "" {
		resolvedMime = data.MimeType
	}

	go func() {
		ctx := context.Background()
		if _, err := h.vectors.IndexMedia(ctx, vectorservice.IndexMediaRequest{
			DocumentID: fileID,
			FileName:   fileName,
			MimeType:   resolvedMime,
			Base64Data: data.Data,
		}); err != nil {
			log.Printf("[indexImage] failed to index %s: %v", fileID, err)
			return
		}
		if err := h.files.SetIndexed(ctx, fileID, true); err != nil {
			log.Printf("[indexImage] failed to mark %s as indexed: %v", fileID, err)
		}
	}()
}

// indexVideo extracts a representative frame from the video and sends it for
// vision captioning. Runs in the background so the upload response is not blocked.
func (h *FileHandler) indexVideo(c *gin.Context, fileID, fileName, _ string) {
	frame, err := h.files.GetVideoFrame(c.Request.Context(), fileID)
	if err != nil {
		log.Printf("[indexVideo] failed to get frame for %s: %v", fileID, err)
		return
	}
	if frame.Data == "" {
		return
	}

	go func() {
		ctx := context.Background()
		if _, err := h.vectors.IndexMedia(ctx, vectorservice.IndexMediaRequest{
			DocumentID: fileID,
			FileName:   fileName,
			MimeType:   "image/jpeg",
			Base64Data: frame.Data,
		}); err != nil {
			log.Printf("[indexVideo] failed to index %s: %v", fileID, err)
			return
		}
		if err := h.files.SetIndexed(ctx, fileID, true); err != nil {
			log.Printf("[indexVideo] failed to mark %s as indexed: %v", fileID, err)
		}
	}()
}

// contentTypeOf guesses the Content-Type from a raw JSON body.
func contentTypeOf(body []byte) string {
	if len(body) > 0 && body[0] == '{' {
		return "application/json; charset=utf-8"
	}
	return "application/octet-stream"
}

func cleanPath(value string) string {
	clean := path.Clean(value)
	if clean == "." {
		return "/"
	}
	return clean
}
