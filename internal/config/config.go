package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	RedisAddr     string
	RedisPassword string
	RedisDB       int

	// DataRoot is the base directory for all persistent data.
	// Set DATA_ROOT to an SSD mount point (e.g. /mnt/ssd) to move all
	// storage off the SD card. Individual paths below default to sub-dirs
	// of DataRoot but can still be overridden independently.
	DataRoot    string
	DBPath      string
	StoragePath string

	FileServiceURL   string
	VectorServiceURL string

	ChromaURL        string
	ChromaCollection string
	ChromaTenant     string
	ChromaDatabase   string

	OllamaURL        string
	OllamaEmbedModel string
	OllamaLLMModel   string
	// OllamaVisionModel is used for image/video captioning.
	// moondream is recommended on Raspberry Pi (~1.7 GB RAM).
	OllamaVisionModel string

	// HTTP client timeouts. Increase on slow/CPU-only hardware.
	// All values are read from env as whole seconds (e.g. OLLAMA_TIMEOUT_SEC=600).
	FileServiceTimeout   time.Duration // API → file-service
	VectorServiceTimeout time.Duration // API → vector-service (long: waits for Ollama)
	OllamaTimeout        time.Duration // vector-service → Ollama
	ChromaTimeout        time.Duration // vector-service → ChromaDB

	// MaxUploadMB is the maximum accepted upload body size in megabytes.
	// Must match client_max_body_size in nginx.conf.
	// Read from MAX_UPLOAD_MB (e.g. MAX_UPLOAD_MB=500).
	MaxUploadMB int64

	// Cache TTLs for the API gateway response cache.
	FileCacheTTL   time.Duration
	VectorCacheTTL time.Duration
}

func Load() *Config {
	_ = godotenv.Load()

	dataRoot := getEnv("DATA_ROOT", "./data")
	return &Config{
		Port:          getEnv("PORT", "8080"),
		RedisAddr:     getEnv("REDIS_ADDR", "redis:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvInt("REDIS_DB", 0),

		DataRoot:    dataRoot,
		DBPath:      getEnv("DB_PATH", dataRoot+"/nec.db"),
		StoragePath: getEnv("STORAGE_PATH", dataRoot+"/files"),

		FileServiceURL:   getEnv("FILE_SERVICE_URL", "http://file-service:8081"),
		VectorServiceURL: getEnv("VECTOR_SERVICE_URL", "http://vector-service:8082"),

		ChromaURL:        getEnv("CHROMA_URL", "http://chromadb:8000"),
		ChromaCollection: getEnv("CHROMA_COLLECTION", "documents"),
		ChromaTenant:     getEnv("CHROMA_TENANT", "default_tenant"),
		ChromaDatabase:   getEnv("CHROMA_DATABASE", "default_database"),

		OllamaURL:         getEnv("OLLAMA_URL", "http://ollama:11434"),
		OllamaEmbedModel:  getEnv("OLLAMA_EMBED_MODEL", "nomic-embed-text"),
		OllamaLLMModel:    getEnv("OLLAMA_LLM_MODEL", "gemma3:1b"),
		OllamaVisionModel: getEnv("OLLAMA_VISION_MODEL", "moondream"),

		FileServiceTimeout:   getEnvSeconds("FILE_SERVICE_TIMEOUT_SEC", 120),
		VectorServiceTimeout: getEnvSeconds("VECTOR_SERVICE_TIMEOUT_SEC", 720),
		OllamaTimeout:        getEnvSeconds("OLLAMA_TIMEOUT_SEC", 600),
		ChromaTimeout:        getEnvSeconds("CHROMA_TIMEOUT_SEC", 60),

		MaxUploadMB: getEnvInt64("MAX_UPLOAD_MB", 500),

		FileCacheTTL:   getEnvSeconds("FILE_CACHE_TTL_SEC", 30),
		VectorCacheTTL: getEnvSeconds("VECTOR_CACHE_TTL_SEC", 60),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if n, err := strconv.Atoi(value); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	if value := os.Getenv(key); value != "" {
		if n, err := strconv.ParseInt(value, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}

// getEnvSeconds reads an env var as a whole-second integer and returns it as a Duration.
func getEnvSeconds(key string, fallbackSecs int) time.Duration {
	if value := os.Getenv(key); value != "" {
		if n, err := strconv.Atoi(value); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return time.Duration(fallbackSecs) * time.Second
}
