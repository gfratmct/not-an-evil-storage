package handler

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/gfratmct/not-an-evil-storage/internal/services/vector/chroma"
	"github.com/gfratmct/not-an-evil-storage/internal/services/vector/chunker"
	"github.com/gfratmct/not-an-evil-storage/internal/services/vector/ollama"
)

type Handler struct {
	chroma *chroma.Client
	ollama *ollama.Client
}

func New(chromaClient *chroma.Client, ollamaClient *ollama.Client) *Handler {
	return &Handler{chroma: chromaClient, ollama: ollamaClient}
}

func (h *Handler) Index(c *gin.Context) {
	var req struct {
		DocumentID string `json:"document_id"`
		FileName   string `json:"file_name"`
		Content    string `json:"content"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.DocumentID == "" || req.FileName == "" || req.Content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "document_id, file_name, and content are required"})
		return
	}

	chunks := chunker.Chunk(req.Content, chunker.DefaultChunkSize, chunker.DefaultChunkOverlap)
	if len(chunks) == 0 {
		c.JSON(http.StatusOK, gin.H{"document_id": req.DocumentID, "chunks_indexed": 0})
		return
	}

	addReq := chroma.AddRequest{
		IDs:        make([]string, 0, len(chunks)),
		Embeddings: make([][]float64, 0, len(chunks)),
		Documents:  make([]string, 0, len(chunks)),
		Metadatas:  make([]map[string]string, 0, len(chunks)),
	}

	for index, chunk := range chunks {
		embedding, err := h.ollama.Embed(c.Request.Context(), chunk)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("failed to embed chunk %d: %v", index, err)})
			return
		}

		addReq.IDs = append(addReq.IDs, fmt.Sprintf("%s-chunk-%d", req.DocumentID, index))
		addReq.Embeddings = append(addReq.Embeddings, embedding)
		addReq.Documents = append(addReq.Documents, chunk)
		addReq.Metadatas = append(addReq.Metadatas, map[string]string{
			"document_id": req.DocumentID,
			"file_name":   req.FileName,
			"chunk_index": strconv.Itoa(index),
		})
	}

	if err := h.chroma.Add(c.Request.Context(), addReq); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to index document"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"document_id": req.DocumentID, "chunks_indexed": len(chunks)})
}

func (h *Handler) Search(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "q is required"})
		return
	}

	limit := parseLimit(c.DefaultQuery("limit", "10"), 10)
	embedding, err := h.ollama.Embed(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to embed query"})
		return
	}

	// print query payload
	log.Printf("search query: %s, embedding length: %d, limit: %d", query, len(embedding), limit)
	log.Printf("embedding sample: %v", embedding[:min(5, len(embedding))]) // log first 5 dimensions of the embedding for debugging
	log.Printf("querying ChromaDB with embedding of length %d and limit %d", len(embedding), limit)

	result, err := h.chroma.Query(c.Request.Context(), embedding, limit)
	if err != nil {
		// verbose error logging for debugging, but return a generic error message to the client
		log.Printf("vector search error: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to query vectors"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"query":   query,
		"results": formatQueryResults(result),
	})
}

func (h *Handler) Ask(c *gin.Context) {
	var req struct {
		Question   string `json:"question"`
		DocumentID string `json:"document_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.Question == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "question is required"})
		return
	}

	embedding, err := h.ollama.Embed(c.Request.Context(), req.Question)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to embed question"})
		return
	}

	var result *chroma.QueryResult
	if req.DocumentID != "" {
		result, err = h.chroma.QueryWhere(c.Request.Context(), embedding, 5, map[string]string{"document_id": req.DocumentID})
	} else {
		result, err = h.chroma.Query(c.Request.Context(), embedding, 5)
	}
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to query context"})
		return
	}

	sources := formatQueryResults(result)
	if len(sources) == 0 {
		c.JSON(http.StatusOK, gin.H{"answer": "No relevant context found.", "sources": []gin.H{}})
		return
	}

	contextChunks := make([]string, 0, len(sources))
	for _, source := range sources {
		contextChunks = append(contextChunks, source["content"].(string))
	}

	answer, err := h.ollama.Generate(
		c.Request.Context(),
		fmt.Sprintf("Context:\n%s\n\nQuestion: %s", strings.Join(contextChunks, "\n\n"), req.Question),
		"You are a helpful assistant. Answer questions based only on the provided context.",
	)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to generate answer"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"answer": answer, "sources": sources})
}

func (h *Handler) DeleteByDocument(c *gin.Context) {
	documentID := c.Param("id")
	if documentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "document id is required"})
		return
	}

	if err := h.chroma.DeleteByDocumentID(c.Request.Context(), documentID); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to delete indexed document"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted", "document_id": documentID})
}

func (h *Handler) GetByDocument(c *gin.Context) {
	documentID := c.Param("id")
	result, err := h.chroma.Get(c.Request.Context(), documentID)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to fetch indexed document"})
		return
	}

	chunks := make([]gin.H, 0, len(result.IDs))
	for index := range result.IDs {
		metadata := map[string]string{}
		if index < len(result.Metadatas) {
			metadata = result.Metadatas[index]
		}
		content := ""
		if index < len(result.Documents) {
			content = result.Documents[index]
		}
		chunkIndex, _ := strconv.Atoi(metadata["chunk_index"])
		chunks = append(chunks, gin.H{
			"id":          result.IDs[index],
			"document_id": metadata["document_id"],
			"file_name":   metadata["file_name"],
			"chunk_index": chunkIndex,
			"content":     content,
		})
	}

	c.JSON(http.StatusOK, gin.H{"document_id": documentID, "chunks": chunks})
}

func formatQueryResults(result *chroma.QueryResult) []gin.H {
	if result == nil || len(result.IDs) == 0 {
		return []gin.H{}
	}

	formatted := make([]gin.H, 0)
	for batchIndex := range result.IDs {
		for itemIndex := range result.IDs[batchIndex] {
			metadata := map[string]string{}
			if batchIndex < len(result.Metadatas) && itemIndex < len(result.Metadatas[batchIndex]) {
				metadata = result.Metadatas[batchIndex][itemIndex]
			}
			content := ""
			if batchIndex < len(result.Documents) && itemIndex < len(result.Documents[batchIndex]) {
				content = result.Documents[batchIndex][itemIndex]
			}
			distance := 0.0
			if batchIndex < len(result.Distances) && itemIndex < len(result.Distances[batchIndex]) {
				distance = result.Distances[batchIndex][itemIndex]
			}
			chunkIndex, _ := strconv.Atoi(metadata["chunk_index"])
			formatted = append(formatted, gin.H{
				"document_id": metadata["document_id"],
				"file_name":   metadata["file_name"],
				"chunk_index": chunkIndex,
				"content":     content,
				"distance":    distance,
			})
		}
	}
	return formatted
}

func parseLimit(value string, fallback int) int {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

// IndexMedia captions an image (or video frame) via the Ollama vision model,
// builds a rich textual document from the caption + file metadata, and stores
// the resulting embedding in ChromaDB so the media can be found via search / RAG.
func (h *Handler) IndexMedia(c *gin.Context) {
	var req struct {
		DocumentID string `json:"document_id"`
		FileName   string `json:"file_name"`
		MimeType   string `json:"mime_type"`
		Base64Data string `json:"base64_data"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.DocumentID == "" || req.FileName == "" || req.Base64Data == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "document_id, file_name, and base64_data are required"})
		return
	}

	caption, err := h.ollama.DescribeImage(c.Request.Context(), req.Base64Data)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to caption media: " + err.Error()})
		return
	}

	// Build a rich searchable document that combines file metadata with the AI caption.
	document := fmt.Sprintf("File: %s. Type: %s. Description: %s", req.FileName, req.MimeType, caption)

	embedding, err := h.ollama.Embed(c.Request.Context(), document)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to embed media caption"})
		return
	}

	addReq := chroma.AddRequest{
		IDs:        []string{req.DocumentID + "-media"},
		Embeddings: [][]float64{embedding},
		Documents:  []string{document},
		Metadatas: []map[string]string{
			{
				"document_id": req.DocumentID,
				"file_name":   req.FileName,
				"mime_type":   req.MimeType,
				"media_type":  "media",
				"caption":     caption,
			},
		},
	}

	if err := h.chroma.Add(c.Request.Context(), addReq); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to store media embedding"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"document_id": req.DocumentID,
		"caption":     caption,
		"indexed":     true,
	})
}
