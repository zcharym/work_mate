package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"ollama-ocr/internal/logger"

	_ "modernc.org/sqlite"
)

// Snippet represents a screenshot/OCR snippet
type Snippet struct {
	ID           string                 `json:"id"`
	ImagePath    string                 `json:"image_path"`
	Text         string                 `json:"text"`
	Status       string                 `json:"status"` // pending, processing, completed, failed
	ErrorMessage string                 `json:"error_message,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	CompletedAt  *time.Time             `json:"completed_at,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// DB wraps the database connection
type DB struct {
	db *sql.DB
}

// NewDB creates a new database connection
func NewDB(dbPath string) (*DB, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	storage := &DB{db: db}
	if err := storage.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	logger.Printf("Database initialized at: %s", dbPath)
	return storage, nil
}

// Close closes the database connection
func (d *DB) Close() error {
	return d.db.Close()
}

// initSchema creates the database schema
func (d *DB) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS snippets (
		id TEXT PRIMARY KEY,
		image_path TEXT NOT NULL,
		text TEXT,
		status TEXT NOT NULL,
		error_message TEXT,
		created_at DATETIME NOT NULL,
		completed_at DATETIME,
		metadata TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_status ON snippets(status);
	CREATE INDEX IF NOT EXISTS idx_created_at ON snippets(created_at);
	`

	_, err := d.db.Exec(schema)
	return err
}

// CreateSnippet creates a new snippet in the database
func (d *DB) CreateSnippet(snippet *Snippet) error {
	var metadataJSON string
	if snippet.Metadata != nil {
		metadataBytes, err := json.Marshal(snippet.Metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
		metadataJSON = string(metadataBytes)
	}

	query := `
	INSERT INTO snippets (id, image_path, text, status, error_message, created_at, completed_at, metadata)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	var completedAt interface{}
	if snippet.CompletedAt != nil {
		completedAt = snippet.CompletedAt.Format(time.RFC3339)
	}

	_, err := d.db.Exec(query,
		snippet.ID,
		snippet.ImagePath,
		snippet.Text,
		snippet.Status,
		snippet.ErrorMessage,
		snippet.CreatedAt.Format(time.RFC3339),
		completedAt,
		metadataJSON,
	)

	if err != nil {
		return fmt.Errorf("failed to create snippet: %w", err)
	}

	logger.Printf("Created snippet: %s (status: %s)", snippet.ID, snippet.Status)
	return nil
}

// GetSnippet retrieves a snippet by ID
func (d *DB) GetSnippet(id string) (*Snippet, error) {
	query := `
	SELECT id, image_path, text, status, error_message, created_at, completed_at, metadata
	FROM snippets
	WHERE id = ?
	`

	var snippet Snippet
	var createdAtStr, completedAtStr sql.NullString
	var metadataJSON sql.NullString

	err := d.db.QueryRow(query, id).Scan(
		&snippet.ID,
		&snippet.ImagePath,
		&snippet.Text,
		&snippet.Status,
		&snippet.ErrorMessage,
		&createdAtStr,
		&completedAtStr,
		&metadataJSON,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("snippet not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get snippet: %w", err)
	}

	// Parse timestamps
	if createdAtStr.Valid {
		if t, err := time.Parse(time.RFC3339, createdAtStr.String); err == nil {
			snippet.CreatedAt = t
		}
	}
	if completedAtStr.Valid {
		if t, err := time.Parse(time.RFC3339, completedAtStr.String); err == nil {
			snippet.CompletedAt = &t
		}
	}

	// Parse metadata
	if metadataJSON.Valid && metadataJSON.String != "" {
		if err := json.Unmarshal([]byte(metadataJSON.String), &snippet.Metadata); err != nil {
			logger.Printf("Warning: failed to unmarshal metadata for snippet %s: %v", id, err)
		}
	}

	return &snippet, nil
}

// ListSnippets retrieves snippets with optional status filter
func (d *DB) ListSnippets(statusFilter string, limit int) ([]*Snippet, error) {
	query := `
	SELECT id, image_path, text, status, error_message, created_at, completed_at, metadata
	FROM snippets
	`
	args := []interface{}{}

	if statusFilter != "" {
		query += " WHERE status = ?"
		args = append(args, statusFilter)
	}

	query += " ORDER BY created_at DESC"

	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list snippets: %w", err)
	}
	defer rows.Close()

	var snippets []*Snippet
	for rows.Next() {
		var snippet Snippet
		var createdAtStr, completedAtStr sql.NullString
		var metadataJSON sql.NullString

		err := rows.Scan(
			&snippet.ID,
			&snippet.ImagePath,
			&snippet.Text,
			&snippet.Status,
			&snippet.ErrorMessage,
			&createdAtStr,
			&completedAtStr,
			&metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan snippet: %w", err)
		}

		// Parse timestamps
		if createdAtStr.Valid {
			if t, err := time.Parse(time.RFC3339, createdAtStr.String); err == nil {
				snippet.CreatedAt = t
			}
		}
		if completedAtStr.Valid {
			if t, err := time.Parse(time.RFC3339, completedAtStr.String); err == nil {
				snippet.CompletedAt = &t
			}
		}

		// Parse metadata
		if metadataJSON.Valid && metadataJSON.String != "" {
			if err := json.Unmarshal([]byte(metadataJSON.String), &snippet.Metadata); err != nil {
				logger.Printf("Warning: failed to unmarshal metadata: %v", err)
			}
		}

		snippets = append(snippets, &snippet)
	}

	return snippets, rows.Err()
}

// UpdateSnippet updates a snippet in the database
func (d *DB) UpdateSnippet(snippet *Snippet) error {
	var metadataJSON string
	if snippet.Metadata != nil {
		metadataBytes, err := json.Marshal(snippet.Metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
		metadataJSON = string(metadataBytes)
	}

	query := `
	UPDATE snippets
	SET image_path = ?, text = ?, status = ?, error_message = ?, completed_at = ?, metadata = ?
	WHERE id = ?
	`

	var completedAt interface{}
	if snippet.CompletedAt != nil {
		completedAt = snippet.CompletedAt.Format(time.RFC3339)
	}

	result, err := d.db.Exec(query,
		snippet.ImagePath,
		snippet.Text,
		snippet.Status,
		snippet.ErrorMessage,
		completedAt,
		metadataJSON,
		snippet.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update snippet: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("snippet not found: %s", snippet.ID)
	}

	logger.Printf("Updated snippet: %s (status: %s)", snippet.ID, snippet.Status)
	return nil
}

// DeleteSnippet deletes a snippet from the database
func (d *DB) DeleteSnippet(id string) error {
	query := `DELETE FROM snippets WHERE id = ?`

	result, err := d.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete snippet: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("snippet not found: %s", id)
	}

	logger.Printf("Deleted snippet: %s", id)
	return nil
}

// GetQueueStatus returns statistics about the queue
func (d *DB) GetQueueStatus() (map[string]int, error) {
	query := `
	SELECT status, COUNT(*) as count
	FROM snippets
	GROUP BY status
	`

	rows, err := d.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get queue status: %w", err)
	}
	defer rows.Close()

	status := make(map[string]int)
	for rows.Next() {
		var s string
		var count int
		if err := rows.Scan(&s, &count); err != nil {
			return nil, fmt.Errorf("failed to scan status: %w", err)
		}
		status[s] = count
	}

	return status, rows.Err()
}

// GetAverageProcessingTime returns the average processing time for completed snippets
func (d *DB) GetAverageProcessingTime() (float64, error) {
	query := `
	SELECT metadata
	FROM snippets
	WHERE status = 'completed' AND metadata IS NOT NULL AND metadata != ''
	`

	rows, err := d.db.Query(query)
	if err != nil {
		return 0, fmt.Errorf("failed to get processing times: %w", err)
	}
	defer rows.Close()

	var totalDuration float64
	var count int

	for rows.Next() {
		var metadataJSON sql.NullString
		if err := rows.Scan(&metadataJSON); err != nil {
			continue
		}

		if !metadataJSON.Valid || metadataJSON.String == "" {
			continue
		}

		var metadata map[string]interface{}
		if err := json.Unmarshal([]byte(metadataJSON.String), &metadata); err != nil {
			continue
		}

		if duration, ok := metadata["processing_duration_seconds"].(float64); ok {
			totalDuration += duration
			count++
		}
	}

	if count == 0 {
		return 0, nil
	}

	return totalDuration / float64(count), nil
}
