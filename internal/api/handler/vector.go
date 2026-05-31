package handler

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"

	"github.com/gin-gonic/gin"

	"github.com/gfratmct/not-an-evil-storage/internal/cache"
	vectorservice "github.com/gfratmct/not-an-evil-storage/internal/services/vector"
)

// VectorHandler proxies all vector-service routes from the gateway.
type VectorHandler struct {
	vectors *vectorservice.Client
	cache   *cache.Cache
}

// NewVectorHandler creates a VectorHandler wired to the provided service client.
func NewVectorHandler(vectors *vectorservice.Client, c *cache.Cache) *VectorHandler {
	return &VectorHandler{vectors: vectors, cache: c}
}

// Proxy returns a handler that reverse-proxies all vector-service routes.
func (h *VectorHandler) Proxy() gin.HandlerFunc {
	target, _ := url.Parse(h.vectors.BaseURL())
	proxy := httputil.NewSingleHostReverseProxy(target)
	original := proxy.Director
	proxy.Director = func(req *http.Request) {
		original(req)
		req.URL.Path = cleanVectorPath(req.URL.Path)
		req.Host = target.Host
	}
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":"vector service unavailable"}`))
	}
	return func(c *gin.Context) { proxy.ServeHTTP(c.Writer, c.Request) }
}

func cleanVectorPath(value string) string {
	clean := path.Clean(value)
	if clean == "." {
		return "/"
	}
	return clean
}
