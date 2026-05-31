package chunker

import "strings"

const (
	DefaultChunkSize    = 400
	DefaultChunkOverlap = 50
)

// Chunk splits text into overlapping word-based chunks.
// size = max words per chunk, overlap = words shared between consecutive chunks.
func Chunk(text string, size, overlap int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	if size <= 0 {
		size = DefaultChunkSize
	}
	if overlap < 0 {
		overlap = 0
	}
	if overlap >= size {
		overlap = size - 1
		if overlap < 0 {
			overlap = 0
		}
	}

	step := size - overlap
	if step <= 0 {
		step = size
	}

	chunks := make([]string, 0)
	for start := 0; start < len(words); start += step {
		end := start + size
		if end > len(words) {
			end = len(words)
		}
		chunks = append(chunks, strings.Join(words[start:end], " "))
		if end == len(words) {
			break
		}
	}
	return chunks
}
