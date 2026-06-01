package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type File struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Path        string    `json:"path"`
	Size        int64     `json:"size"`
	ContentType string    `json:"content_type"`
	MimeType    string    `json:"mime_type"`
	Indexed     bool      `json:"indexed"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type DB struct {
	db *sql.DB
}

func New(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}

	dsn := fmt.Sprintf("%s?_journal_mode=WAL&_busy_timeout=5000", path)
	sqlDB, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	database := &DB{db: sqlDB}
	if err := database.migrate(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}

	return database, nil
}

func (d *DB) migrate() error {
	const query = `
CREATE TABLE IF NOT EXISTS files (
    id           TEXT PRIMARY KEY,
    name         TEXT NOT NULL,
    path         TEXT NOT NULL,
    size         INTEGER NOT NULL,
    content_type TEXT NOT NULL,
    mime_type    TEXT NOT NULL DEFAULT '',
    indexed      INTEGER NOT NULL DEFAULT 0,
    created_at   DATETIME NOT NULL,
    updated_at   DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_files_name ON files(name);
CREATE INDEX IF NOT EXISTS idx_files_created ON files(created_at DESC);
`

	if _, err := d.db.Exec(query); err != nil {
		return fmt.Errorf("migrate sqlite database: %w", err)
	}
	return nil
}

func (d *DB) Insert(f *File) error {
	now := time.Now().UTC()
	if f.CreatedAt.IsZero() {
		f.CreatedAt = now
	}
	if f.UpdatedAt.IsZero() {
		f.UpdatedAt = now
	}

	_, err := d.db.Exec(
		`INSERT INTO files (id, name, path, size, content_type, mime_type, indexed, created_at, updated_at)
 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		f.ID,
		f.Name,
		f.Path,
		f.Size,
		f.ContentType,
		f.MimeType,
		boolToInt(f.Indexed),
		f.CreatedAt.Format(time.RFC3339Nano),
		f.UpdatedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("insert file: %w", err)
	}
	return nil
}

func (d *DB) GetByID(id string) (*File, error) {
	row := d.db.QueryRow(`SELECT id, name, path, size, content_type, mime_type, indexed, created_at, updated_at FROM files WHERE id = ?`, id)
	file, err := scanFile(row.Scan)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func (d *DB) List(limit, offset int) ([]*File, int, error) {
	var total int
	if err := d.db.QueryRow(`SELECT COUNT(*) FROM files`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count files: %w", err)
	}

	rows, err := d.db.Query(`SELECT id, name, path, size, content_type, mime_type, indexed, created_at, updated_at FROM files ORDER BY created_at DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list files: %w", err)
	}
	defer rows.Close()

	files := make([]*File, 0)
	for rows.Next() {
		file, err := scanFile(rows.Scan)
		if err != nil {
			return nil, 0, err
		}
		files = append(files, file)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate files: %w", err)
	}

	return files, total, nil
}

func (d *DB) Search(query string, limit int) ([]*File, error) {
	rows, err := d.db.Query(`SELECT id, name, path, size, content_type, mime_type, indexed, created_at, updated_at FROM files WHERE name LIKE ? ORDER BY created_at DESC LIMIT ?`, "%"+query+"%", limit)
	if err != nil {
		return nil, fmt.Errorf("search files: %w", err)
	}
	defer rows.Close()

	files := make([]*File, 0)
	for rows.Next() {
		file, err := scanFile(rows.Scan)
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate file search: %w", err)
	}

	return files, nil
}

func (d *DB) SetIndexed(id string, indexed bool) error {
	_, err := d.db.Exec(`UPDATE files SET indexed = ?, updated_at = ? WHERE id = ?`, boolToInt(indexed), time.Now().UTC().Format(time.RFC3339Nano), id)
	if err != nil {
		return fmt.Errorf("set indexed: %w", err)
	}
	return nil
}

// ListPending returns all files where indexed = false.
func (d *DB) ListPending() ([]*File, error) {
	rows, err := d.db.Query(`SELECT id, name, path, size, content_type, mime_type, indexed, created_at, updated_at FROM files WHERE indexed = 0 ORDER BY created_at ASC`)
	if err != nil {
		return nil, fmt.Errorf("list pending files: %w", err)
	}
	defer rows.Close()

	files := make([]*File, 0)
	for rows.Next() {
		file, err := scanFile(rows.Scan)
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, rows.Err()
}

func (d *DB) Delete(id string) error {
	_, err := d.db.Exec(`DELETE FROM files WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete file: %w", err)
	}
	return nil
}

func (d *DB) Close() error {
	return d.db.Close()
}

func scanFile(scan func(dest ...interface{}) error) (*File, error) {
	var (
		file      File
		indexed   int
		createdAt string
		updatedAt string
	)

	if err := scan(&file.ID, &file.Name, &file.Path, &file.Size, &file.ContentType, &file.MimeType, &indexed, &createdAt, &updatedAt); err != nil {
		return nil, err
	}

	file.Indexed = indexed == 1

	parsedCreatedAt, err := parseTime(createdAt)
	if err != nil {
		return nil, fmt.Errorf("parse created_at: %w", err)
	}
	parsedUpdatedAt, err := parseTime(updatedAt)
	if err != nil {
		return nil, fmt.Errorf("parse updated_at: %w", err)
	}
	file.CreatedAt = parsedCreatedAt
	file.UpdatedAt = parsedUpdatedAt

	return &file, nil
}

func parseTime(value string) (time.Time, error) {
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05",
	}

	trimmed := strings.TrimSpace(value)
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			return parsed, nil
		}
	}

	return time.Time{}, fmt.Errorf("unsupported time format %q", value)
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
