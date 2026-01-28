package queue

import (
	"context"
	"fmt"
	"image"
	"os"
	"sync"
	"time"

	"ollama-ocr/internal/logger"
	"ollama-ocr/internal/ocr"
	"ollama-ocr/internal/storage"
)

// Queue manages OCR job processing
type Queue struct {
	storage     *storage.DB
	imageStore  *storage.ImageStore
	ocrService  *ocr.Service
	maxWorkers  int
	workers     sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
	mu          sync.Mutex
	processing  map[string]bool
}

// NewQueue creates a new OCR queue
func NewQueue(storage *storage.DB, imageStore *storage.ImageStore, ocrService *ocr.Service, maxWorkers int) *Queue {
	if maxWorkers <= 0 {
		maxWorkers = 1
	}

	ctx, cancel := context.WithCancel(context.Background())
	return &Queue{
		storage:    storage,
		imageStore: imageStore,
		ocrService: ocrService,
		maxWorkers: maxWorkers,
		ctx:        ctx,
		cancel:     cancel,
		processing: make(map[string]bool),
	}
}

// Start begins processing the queue
func (q *Queue) Start() {
	logger.Printf("Starting OCR queue with %d workers", q.maxWorkers)
	for i := 0; i < q.maxWorkers; i++ {
		q.workers.Add(1)
		go q.worker(i)
	}
}

// Stop stops processing the queue
func (q *Queue) Stop() {
	logger.Printf("Stopping OCR queue")
	q.cancel()
	q.workers.Wait()
	logger.Printf("OCR queue stopped")
}

// worker processes jobs from the queue
func (q *Queue) worker(id int) {
	defer q.workers.Done()

	ticker := time.NewTicker(2 * time.Second) // Check for new jobs every 2 seconds
	defer ticker.Stop()

	for {
		select {
		case <-q.ctx.Done():
			return
		case <-ticker.C:
			q.processNextJob(id)
		}
	}
}

// processNextJob picks up the next pending job and processes it
func (q *Queue) processNextJob(workerID int) {
	// Get next pending snippet
	snippets, err := q.storage.ListSnippets("pending", 1)
	if err != nil {
		logger.Printf("Worker %d: failed to get pending snippets: %v", workerID, err)
		return
	}

	if len(snippets) == 0 {
		return // No pending jobs
	}

	snippet := snippets[0]

	// Check if already processing
	q.mu.Lock()
	if q.processing[snippet.ID] {
		q.mu.Unlock()
		return
	}
	q.processing[snippet.ID] = true
	q.mu.Unlock()

	// Mark as processing
	snippet.Status = "processing"
	if err := q.storage.UpdateSnippet(snippet); err != nil {
		logger.Printf("Worker %d: failed to update snippet status to processing: %v", workerID, err)
		q.mu.Lock()
		delete(q.processing, snippet.ID)
		q.mu.Unlock()
		return
	}

	logger.Printf("Worker %d: Processing snippet %s", workerID, snippet.ID)

	// Track processing start time
	startTime := time.Now()

	// Process the OCR
	err = q.processOCR(snippet)

	// Calculate processing duration
	duration := time.Since(startTime)

	// Update status
	now := time.Now()
	snippet.CompletedAt = &now
	
	// Store processing duration in metadata
	if snippet.Metadata == nil {
		snippet.Metadata = make(map[string]interface{})
	}
	snippet.Metadata["processing_duration_seconds"] = duration.Seconds()
	
	if err != nil {
		snippet.Status = "failed"
		snippet.ErrorMessage = err.Error()
		logger.Printf("Worker %d: Failed to process snippet %s: %v (took %.2fs)", workerID, snippet.ID, err, duration.Seconds())
	} else {
		snippet.Status = "completed"
		logger.Printf("Worker %d: Completed processing snippet %s (took %.2fs)", workerID, snippet.ID, duration.Seconds())
	}

	if updateErr := q.storage.UpdateSnippet(snippet); updateErr != nil {
		logger.Printf("Worker %d: Failed to update snippet status: %v", workerID, updateErr)
	}

	q.mu.Lock()
	delete(q.processing, snippet.ID)
	q.mu.Unlock()
}

// processOCR performs OCR on a snippet's image
func (q *Queue) processOCR(snippet *storage.Snippet) error {
	// Load image from file
	file, err := os.Open(snippet.ImagePath)
	if err != nil {
		return fmt.Errorf("failed to open image file: %w", err)
	}
	defer file.Close()

	// Decode image
	img, _, err := image.Decode(file)
	if err != nil {
		return fmt.Errorf("failed to decode image: %w", err)
	}

	// Perform OCR
	text, err := q.ocrService.ExtractText(img)
	if err != nil {
		return fmt.Errorf("OCR failed: %w", err)
	}

	// Update snippet with extracted text
	snippet.Text = text
	return nil
}
