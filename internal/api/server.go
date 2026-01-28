package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"ollama-ocr/internal/clipboard"
	"ollama-ocr/internal/logger"
	"ollama-ocr/internal/storage"
)

// Server provides HTTP API for CLI communication
type Server struct {
	storage      *storage.DB
	imageStore   *storage.ImageStore
	clipboard    *clipboard.Handler
	port         int
	server       *http.Server
}

// NewServer creates a new API server
func NewServer(storage *storage.DB, imageStore *storage.ImageStore, clipboard *clipboard.Handler, port int) *Server {
	return &Server{
		storage:    storage,
		imageStore: imageStore,
		clipboard:  clipboard,
		port:       port,
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("/api/snippets", s.handleSnippets)
	mux.HandleFunc("/api/snippets/", s.handleSnippetByID)
	mux.HandleFunc("/api/status", s.handleStatus)

	s.server = &http.Server{
		Addr:    fmt.Sprintf("localhost:%d", s.port),
		Handler: mux,
	}

	logger.Printf("Starting API server on %s", s.server.Addr)
	go func() {
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Printf("API server error: %v", err)
		}
	}()

	return nil
}

// Stop stops the HTTP server
func (s *Server) Stop() error {
	if s.server != nil {
		logger.Printf("Stopping API server")
		return s.server.Close()
	}
	return nil
}

// handleSnippets handles GET (list) and POST (create) requests
func (s *Server) handleSnippets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleListSnippets(w, r)
	case http.MethodPost:
		s.handleCreateSnippet(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleListSnippets returns a list of snippets
func (s *Server) handleListSnippets(w http.ResponseWriter, r *http.Request) {
	statusFilter := r.URL.Query().Get("status")
	limit := 0
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		fmt.Sscanf(limitStr, "%d", &limit)
	}

	snippets, err := s.storage.ListSnippets(statusFilter, limit)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to list snippets: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(snippets)
}

// handleCreateSnippet creates a new snippet from clipboard
func (s *Server) handleCreateSnippet(w http.ResponseWriter, r *http.Request) {
	// Check if clipboard has image
	if !s.clipboard.HasImage() {
		http.Error(w, "No image found in clipboard", http.StatusBadRequest)
		return
	}

	// Get image from clipboard
	img, err := s.clipboard.GetImage()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get image from clipboard: %v", err), http.StatusInternalServerError)
		return
	}

	// Save image
	imagePath, err := s.imageStore.SaveImage(img)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to save image: %v", err), http.StatusInternalServerError)
		return
	}

	// Create snippet
	snippet := &storage.Snippet{
		ID:        generateID(),
		ImagePath: imagePath,
		Status:    "pending",
		CreatedAt: time.Now(),
	}

	if err := s.storage.CreateSnippet(snippet); err != nil {
		os.Remove(imagePath) // Clean up image on error
		http.Error(w, fmt.Sprintf("Failed to create snippet: %v", err), http.StatusInternalServerError)
		return
	}

	logger.Printf("Created snippet via API: %s", snippet.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(snippet)
}

// handleSnippetByID handles operations on a specific snippet
func (s *Server) handleSnippetByID(w http.ResponseWriter, r *http.Request) {
	// Extract ID from path: /api/snippets/{id} or /api/snippets/{id}/...
	path := strings.TrimPrefix(r.URL.Path, "/api/snippets/")
	parts := strings.Split(path, "/")
	id := parts[0]

	if id == "" {
		http.Error(w, "Snippet ID required", http.StatusBadRequest)
		return
	}

	// Handle sub-paths
	if len(parts) > 1 {
		switch parts[1] {
		case "text":
			s.handleGetSnippetText(w, r, id)
			return
		case "select":
			s.handleSelectSnippet(w, r, id)
			return
		}
	}

	// Handle main operations
	switch r.Method {
	case http.MethodGet:
		s.handleGetSnippet(w, r, id)
	case http.MethodDelete:
		s.handleDeleteSnippet(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGetSnippet returns a specific snippet
func (s *Server) handleGetSnippet(w http.ResponseWriter, r *http.Request, id string) {
	snippet, err := s.storage.GetSnippet(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Snippet not found: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(snippet)
}

// handleGetSnippetText returns just the text of a snippet
func (s *Server) handleGetSnippetText(w http.ResponseWriter, r *http.Request, id string) {
	snippet, err := s.storage.GetSnippet(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Snippet not found: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(snippet.Text))
}

// handleSelectSnippet copies snippet text to clipboard
func (s *Server) handleSelectSnippet(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	snippet, err := s.storage.GetSnippet(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Snippet not found: %v", err), http.StatusNotFound)
		return
	}

	if snippet.Status != "completed" {
		http.Error(w, "Snippet is not completed", http.StatusBadRequest)
		return
	}

	if snippet.Text == "" {
		http.Error(w, "Snippet has no text", http.StatusBadRequest)
		return
	}

	// Copy to clipboard
	if err := s.clipboard.SetText(snippet.Text); err != nil {
		http.Error(w, fmt.Sprintf("Failed to copy to clipboard: %v", err), http.StatusInternalServerError)
		return
	}

	logger.Printf("Selected snippet %s (copied to clipboard)", id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": "Text copied to clipboard"})
}

// handleDeleteSnippet deletes a snippet
func (s *Server) handleDeleteSnippet(w http.ResponseWriter, r *http.Request, id string) {
	snippet, err := s.storage.GetSnippet(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Snippet not found: %v", err), http.StatusNotFound)
		return
	}

	// Delete image file
	if err := s.imageStore.DeleteImage(snippet.ImagePath); err != nil {
		logger.Printf("Warning: failed to delete image file: %v", err)
	}

	// Delete from database
	if err := s.storage.DeleteSnippet(id); err != nil {
		http.Error(w, fmt.Sprintf("Failed to delete snippet: %v", err), http.StatusInternalServerError)
		return
	}

	logger.Printf("Deleted snippet via API: %s", id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

// handleStatus returns queue status
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	status, err := s.storage.GetQueueStatus()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get status: %v", err), http.StatusInternalServerError)
		return
	}

	avgTime, err := s.storage.GetAverageProcessingTime()
	if err != nil {
		logger.Printf("Warning: failed to get average processing time: %v", err)
		avgTime = 0
	}

	response := map[string]interface{}{
		"status":              status,
		"avg_processing_time": avgTime,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// generateID generates a unique ID for snippets
func generateID() string {
	return fmt.Sprintf("%d-%x", time.Now().UnixNano(), time.Now().Unix()%10000)
}
