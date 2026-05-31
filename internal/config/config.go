package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	RedisAddr        string
	RedisPassword    string
	RedisDB          int
	// DataRoot is the base directory for all persistent data.
	// Set DATA_ROOT to an SSD mount point (e.g. /mnt/ssd) to move all
	// storage off the SD card. Individual paths below default to sub-dirs
	// of DataRoot but can still be overridden independently.
	DataRoot         string
	DBPath           string
	StoragePath      string
	FileServiceURL   string
	VectorServiceURL string
	ChromaURL        string
	ChromaCollection string
	OllamaURL        string
	OllamaEmbedModel string
	OllamaLLMModel   string
	// OllamaVisionModel is used for image/video captioning.
	// moondream is recommended on Raspberry Pi (~1.7 GB RAM).
	OllamaVisionModel string
}

func Load() *Config {
	_ = godotenv.Load()

	dataRoot := getEnv("DATA_ROOT", "./data")
	return &Config{
		Port:              getEnv("PORT", "8080"),
		RedisAddr:         getEnv("REDIS_ADDR", "redis:6379"),
		RedisPassword:     getEnv("REDIS_PASSWORD", ""),
		RedisDB:           getEnvInt("REDIS_DB", 0),
		DataRoot:          dataRoot,
		DBPath:            getEnv("DB_PATH", dataRoot+"/nec.db"),
		StoragePath:       getEnv("STORAGE_PATH", dataRoot+"/files"),
		FileServiceURL:    getEnv("FILE_SERVICE_URL", "http://file-service:8081"),
		VectorServiceURL:  getEnv("VECTOR_SERVICE_URL", "http://vector-service:8082"),
		ChromaURL:         getEnv("CHROMA_URL", "http://chromadb:8000"),
		ChromaCollection:  getEnv("CHROMA_COLLECTION", "documents"),
		OllamaURL:         getEnv("OLLAMA_URL", "http://ollama:11434"),
		OllamaEmbedModel:  getEnv("OLLAMA_EMBED_MODEL", "nomic-embed-text"),
		OllamaLLMModel:    getEnv("OLLAMA_LLM_MODEL", "gemma3:1b"),
		OllamaVisionModel: getEnv("OLLAMA_VISION_MODEL", "moondream"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
