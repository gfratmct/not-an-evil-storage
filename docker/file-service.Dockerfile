FROM golang:1.22-alpine AS builder
RUN apk add --no-cache gcc musl-dev
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o /bin/file-service ./cmd/file-service

FROM alpine:3.19
RUN apk add --no-cache ca-certificates ffmpeg && mkdir -p /data/files
COPY --from=builder /bin/file-service /bin/file-service
VOLUME ["/data"]
EXPOSE 8081
ENTRYPOINT ["/bin/file-service"]
