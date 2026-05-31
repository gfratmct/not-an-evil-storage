# Not an Evil Storage

A self-hosted, privacy-first cloud storage backend with semantic search and RAG think Google Drive, but fully local. Designed to run on a **Raspberry Pi** with an SSD.

- **File storage** upload, download, and search files (text, images, videos)
- **Semantic search** vector embeddings via Ollama + ChromaDB
- **AI captioning** images and videos are automatically described by a local vision model so they become searchable
- **RAG / Ask** ask questions answered from your own files
- **No external APIs** 100 % local, no telemetry

---

## Architecture

```text
                           ┌──────────────────────────┐
                           │    API Gateway :8080     │
                           │  (Gin + Redis cache)     │
                           └────────┬────────┬────────┘
                                    │        │
                 ┌──────────────────┘        └───────────────────┐
                 ▼                                               ▼
   ┌─────────────────────────┐                   ┌─────────────────────────┐
   │  File Service  :8081    │                   │  Vector Service :8082   │
   │  SQLite + local FS      │                   │  ChromaDB + Ollama      │
   └─────────────────────────┘                   └─────────────────────────┘
```

Upload flow:
1. Gateway forwards file to **File Service** → saved to disk, metadata in SQLite
2. Gateway detects MIME type:
   - `text/*` → extract text → chunk → embed → store in ChromaDB
   - `image/*` → base64 encode → Ollama vision caption → embed caption → ChromaDB
   - `video/*` → ffmpeg extracts frame → base64 → vision caption → embed → ChromaDB

---

## Project layout

```text
not-an-evil-storage/
├── cmd/
│   ├── api/main.go              # API Gateway entry point
│   ├── file-service/main.go     # File Service entry point
│   └── vector-service/main.go   # Vector Service entry point
├── internal/
│   ├── api/
│   │   ├── handler/             # Upload orchestration, reverse proxy
│   │   ├── middleware/          # Redis cache, structured logger
│   │   └── router/              # Gateway routes
│   ├── cache/redis.go           # Redis wrapper
│   ├── config/config.go         # Unified config (env vars + defaults)
│   └── services/
│       ├── file/
│       │   ├── db/db.go         # SQLite metadata (WAL mode)
│       │   ├── fs/handler.go    # Disk I/O, base64, ffmpeg frame extraction
│       │   ├── handler/         # Upload, download, base64, video frame handlers
│       │   └── router/          # /v1/files routes
│       └── vector/
│           ├── chroma/          # ChromaDB HTTP client
│           ├── chunker/         # Overlapping word-based text chunking
│           ├── ollama/          # Embed, Generate, DescribeImage (vision)
│           ├── handler/         # Index, IndexMedia, Search, Ask
│           └── router/          # /v1/vectors routes
├── docker/
│   ├── api.Dockerfile
│   ├── file-service.Dockerfile  # Includes ffmpeg
│   └── vector-service.Dockerfile
├── docker-compose.yml
└── .env.example
```

---

## Raspberry Pi setup guide

This guide targets **Raspberry Pi 4 or 5** (4 GB+ RAM) running **Raspberry Pi OS 64-bit (Bookworm)**.

### 1 Install Raspberry Pi OS (64-bit)

Use [Raspberry Pi Imager](https://www.raspberrypi.com/software/) to flash **Raspberry Pi OS Lite 64-bit** to your SD card. Enable SSH in the imager settings so you can connect headlessly.

### 2 Mount an SSD or external drive

Storing the database, files, and Ollama models on an SSD dramatically extends SD-card life and improves performance.

```bash
# Find the drive
lsblk

# Format (only if new or you want to wipe)
sudo mkfs.ext4 /dev/sda1

# Create a mount point
sudo mkdir -p /mnt/ssd

# Mount it
sudo mount /dev/sda1 /mnt/ssd

# Make it mount on boot add to /etc/fstab:
echo '/dev/sda1  /mnt/ssd  ext4  defaults,noatime  0  2' | sudo tee -a /etc/fstab

# Verify
df -h /mnt/ssd
```

> **Tip:** Use `noatime` in fstab to reduce unnecessary writes.

### 3 Install Docker

```bash
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER
newgrp docker
```

### 4 Clone the repo and configure

```bash
git clone https://github.com/gfratmct/not-an-evil-storage.git
cd not-an-evil-storage

cp .env.example .env
```

Edit `.env` and point `DATA_ROOT` at your SSD:

```env
DATA_ROOT=/mnt/ssd
```

All databases, uploaded files, and ChromaDB vectors will live under `/mnt/ssd`.

### 5 Start the stack

```bash
docker compose up -d --build
```

This starts: Redis, ChromaDB, Ollama, File Service, Vector Service, API Gateway.

### 6 Pull Ollama models (first run only)

Wait for the Ollama container to become healthy, then pull the recommended models:

```bash
# Embedding model 274 MB, very fast on CPU
docker exec -it not-an-evil-storage-ollama-1 ollama pull nomic-embed-text

# LLM for RAG/Ask 815 MB, runs in ~1 GB RAM
docker exec -it not-an-evil-storage-ollama-1 ollama pull gemma3:1b

# Vision model for image & video captioning 1.7 GB
docker exec -it not-an-evil-storage-ollama-1 ollama pull moondream
```

> **Model size vs RAM guide for Raspberry Pi:**
> | Model | Size | Min RAM |
> |-------|------|---------|
> | nomic-embed-text | ~274 MB | 1 GB |
> | gemma3:1b | ~815 MB | 2 GB |
> | moondream (vision) | ~1.7 GB | 4 GB |
> | llava:7b (vision, higher quality) | ~4.7 GB | 8 GB |
>
> On a 4 GB Pi, all three recommended models can be loaded sequentially (not simultaneously). The system unloads each model after use.

### 7 Verify

```bash
# All services healthy?
docker compose ps

# API gateway up?
curl http://localhost:8080/health

# File service up?
curl http://localhost:8081/health

# Vector service up?
curl http://localhost:8082/health
```

---

## Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `DATA_ROOT` | `./data` | Base path for all persistent data (SSD mount recommended) |
| `PORT` | `8080` | HTTP port (overridden per service by docker-compose) |
| `REDIS_ADDR` | `redis:6379` | Redis address |
| `REDIS_PASSWORD` | _(empty)_ | Redis password |
| `REDIS_DB` | `0` | Redis database index |
| `DB_PATH` | `$DATA_ROOT/nec.db` | SQLite database file path |
| `STORAGE_PATH` | `$DATA_ROOT/files` | Directory for uploaded files |
| `CHROMA_URL` | `http://chromadb:8000` | ChromaDB base URL |
| `CHROMA_COLLECTION` | `documents` | ChromaDB collection name |
| `OLLAMA_URL` | `http://ollama:11434` | Ollama base URL |
| `OLLAMA_EMBED_MODEL` | `nomic-embed-text` | Model for text embeddings |
| `OLLAMA_LLM_MODEL` | `gemma3:1b` | Model for RAG / Ask |
| `OLLAMA_VISION_MODEL` | `moondream` | Model for image / video captioning |
| `FILE_SERVICE_URL` | `http://file-service:8081` | File service URL (used by gateway) |
| `VECTOR_SERVICE_URL` | `http://vector-service:8082` | Vector service URL (used by gateway) |

---

## API reference

All requests go to the **API Gateway** on port `8080`.

### Files

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/v1/files/upload` | Upload a file (multipart `file` field). Auto-indexes after upload. |
| `GET` | `/v1/files` | List all files |
| `GET` | `/v1/files/search?q=...` | Full-text search by file name |
| `GET` | `/v1/files/:id` | Get file metadata |
| `GET` | `/v1/files/:id/download` | Download file bytes |
| `GET` | `/v1/files/:id/content` | Get extracted text content (text files only) |
| `GET` | `/v1/files/:id/base64` | Get file as base64 string (images) |
| `GET` | `/v1/files/:id/frame` | Extract representative video frame as base64 JPEG |
| `DELETE` | `/v1/files/:id` | Delete file |
| `PATCH` | `/v1/files/:id/indexed` | Manually set `{"indexed": true/false}` |

### Vectors / Search / RAG

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/v1/vectors/index` | Index a text document `{"document_id","file_name","content"}` |
| `POST` | `/v1/vectors/index-media` | Index an image/video `{"document_id","file_name","mime_type","base64_data"}` |
| `GET` | `/v1/vectors/search?q=...&limit=10` | Semantic vector search |
| `POST` | `/v1/vectors/ask` | RAG query `{"question","document_id?"}` |
| `GET` | `/v1/vectors/document/:id` | Get all indexed chunks for a document |
| `DELETE` | `/v1/vectors/document/:id` | Remove all indexed chunks for a document |

### Example: upload and search

```bash
# Upload a photo
curl -X POST http://localhost:8080/v1/files/upload \
  -F "file=@photo.jpg"

# Wait a moment for async captioning, then search semantically
curl "http://localhost:8080/v1/vectors/search?q=dog+playing+in+the+park"

# Ask a question across all your files
curl -X POST http://localhost:8080/v1/vectors/ask \
  -H "Content-Type: application/json" \
  -d '{"question":"What photos do I have of dogs?"}'
```

---

## Local development (without Docker)

Requires: Go 1.22+, Redis, ChromaDB, Ollama, and ffmpeg all running locally.

```bash
cp .env.example .env
# Edit .env change redis/chroma/ollama URLs to localhost

# Run each service in a separate terminal
PORT=8081 go run ./cmd/file-service
PORT=8082 go run ./cmd/vector-service
PORT=8080 go run ./cmd/api
```

Build all binaries:
```bash
go build ./...
```

---

## Notes

- The API gateway automatically detects MIME type after upload and routes to the appropriate indexing pipeline (text, image, or video).
- Images are captioned using the configured vision model; video frames are extracted at 10 % of the video duration.
- ChromaDB vector data and the SQLite database are both stored under `DATA_ROOT` keep this on your SSD.
- Docker Compose overrides `PORT` per service via `environment:` so the shared `.env` file does not need separate port entries.
- Ollama runs fully on CPU on Raspberry Pi. The Pi 5 is significantly faster than the Pi 4 for inference.

