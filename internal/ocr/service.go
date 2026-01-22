package ocr

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"strings"

	"ollama-ocr/internal/logger"
)

// Service handles OCR operations via Ollama API
type Service struct {
	client  *http.Client
	baseURL string
	model   string
}

// Config holds configuration for the OCR service
type Config struct {
	BaseURL string
	Model   string
}

// OllamaRequest represents the request structure for Ollama API
type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Images []string `json:"images,omitempty"`
	Stream bool   `json:"stream"`
}

// OllamaResponse represents the response structure from Ollama API
type OllamaResponse struct {
	Model              string `json:"model"`
	CreatedAt          string `json:"created_at"`
	Response           string `json:"response"`
	Done               bool   `json:"done"`
	DoneReason         string `json:"done_reason,omitempty"`
	Context            []int  `json:"context,omitempty"`
	TotalDuration      int64  `json:"total_duration,omitempty"`
	LoadDuration       int64  `json:"load_duration,omitempty"`
	PromptEvalCount    int    `json:"prompt_eval_count,omitempty"`
	PromptEvalDuration int64  `json:"prompt_eval_duration,omitempty"`
	EvalCount          int    `json:"eval_count,omitempty"`
	EvalDuration       int64  `json:"eval_duration,omitempty"`
}

// NewService creates a new OCR service instance
func NewService(cfg Config) *Service {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:11434"
	}
	if cfg.Model == "" {
		cfg.Model = "llava" // Default vision model for Ollama
	}

	return &Service{
		client:  &http.Client{},
		baseURL: cfg.BaseURL,
		model:   cfg.Model,
	}
}

// ExtractText extracts text from an image using Ollama
func (s *Service) ExtractText(img image.Image) (string, error) {
	bounds := img.Bounds()
	logger.Printf("Extracting text from image: %dx%d pixels, model: %s", bounds.Dx(), bounds.Dy(), s.model)

	// Convert image to base64
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		logger.Printf("Failed to encode image to PNG: %v", err)
		return "", fmt.Errorf("failed to encode image: %w", err)
	}

	base64Image := base64.StdEncoding.EncodeToString(buf.Bytes())
	logger.Printf("Image encoded to base64, size: %d bytes", len(base64Image))

	// Prepare the prompt based on image characteristics
	prompt := s.buildPrompt(img)
	logger.Printf("Using prompt for OCR extraction")

	request := OllamaRequest{
		Model:  s.model,
		Prompt: prompt,
		Images: []string{base64Image},
		Stream: false,
	}

	logger.Printf("Calling Ollama API at %s/api/generate with model %s", s.baseURL, s.model)
	response, err := s.callOllama(request)
	if err != nil {
		logger.Printf("Ollama API call failed: %v", err)
		return "", fmt.Errorf("Ollama API call failed: %w", err)
	}

	processedResponse := s.postProcessResponse(response)
	logger.Printf("OCR extraction completed, extracted text length: %d characters", len(processedResponse))
	return processedResponse, nil
}

// buildPrompt creates an optimized prompt based on image characteristics
func (s *Service) buildPrompt(img image.Image) string {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// For code screenshots, we want a more detailed extraction
	if width > height * 2 {
		return `You are an OCR tool specialized in extracting text from images.
Analyze this image and extract all visible text accurately.
If the image contains code, preserve the exact formatting, indentation, and line breaks.
Return ONLY the extracted text, no explanations or additional text.`
	}

	return `You are an OCR tool specialized in extracting text from images.
Analyze this image and extract all visible text accurately.
Return ONLY the extracted text, no explanations or additional text.`
}

// callOllama makes the API call to Ollama
func (s *Service) callOllama(request OllamaRequest) (string, error) {
	jsonData, err := json.Marshal(request)
	if err != nil {
		logger.Printf("Failed to marshal Ollama request: %v", err)
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/api/generate", s.baseURL)
	logger.Printf("Sending POST request to %s", url)
	resp, err := s.client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		logger.Printf("HTTP request to Ollama failed: %v", err)
		return "", fmt.Errorf("failed to call Ollama API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		logger.Printf("Ollama API returned error status %d: %s", resp.StatusCode, string(body))
		return "", fmt.Errorf("Ollama API returned status %d: %s", resp.StatusCode, string(body))
	}

	logger.Printf("Ollama API call successful, status: %d", resp.StatusCode)

	var ollamaResp OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		logger.Printf("Failed to decode Ollama response: %v", err)
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	logger.Printf("Ollama response decoded successfully, response length: %d characters", len(ollamaResp.Response))
	return ollamaResp.Response, nil
}

// postProcessResponse cleans up the extracted text
func (s *Service) postProcessResponse(response string) string {
	// Remove code blocks with language identifiers
	response = strings.ReplaceAll(response, "```python", "```")
	response = strings.ReplaceAll(response, "```javascript", "```")
	response = strings.ReplaceAll(response, "```go", "```")
	response = strings.ReplaceAll(response, "```java", "```")
	response = strings.ReplaceAll(response, "```c", "```")
	response = strings.ReplaceAll(response, "```cpp", "```")
	response = strings.ReplaceAll(response, "```rust", "```")
	response = strings.ReplaceAll(response, "```typescript", "```")
	response = strings.ReplaceAll(response, "```bash", "```")
	response = strings.ReplaceAll(response, "```shell", "```")
	response = strings.ReplaceAll(response, "```text", "```")
	response = strings.ReplaceAll(response, "```code", "```")

	// Trim spaces and code block markers
	response = strings.TrimSpace(response)
	response = strings.TrimPrefix(response, "```")
	response = strings.TrimSuffix(response, "```")

	// Clean up markdown artifacts
	response = strings.ReplaceAll(response, "**", "")

	// Remove explanations that sometimes get added
	if strings.Contains(response, "Here is the extracted text:") {
		parts := strings.SplitN(response, "Here is the extracted text:", 2)
		if len(parts) > 1 {
			response = strings.TrimSpace(parts[1])
		}
	}

	if strings.Contains(response, "Here is the text from the image:") {
		parts := strings.SplitN(response, "Here is the text from the image:", 2)
		if len(parts) > 1 {
			response = strings.TrimSpace(parts[1])
		}
	}

	return strings.TrimSpace(response)
}

// HealthCheck checks if Ollama is running and accessible
func (s *Service) HealthCheck() error {
	url := fmt.Sprintf("%s/api/tags", s.baseURL)
	logger.Printf("Health check: connecting to Ollama at %s", url)
	resp, err := s.client.Get(url)
	if err != nil {
		logger.Printf("Health check failed: %v", err)
		return fmt.Errorf("failed to connect to Ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logger.Printf("Health check failed: Ollama returned status %d", resp.StatusCode)
		return fmt.Errorf("Ollama returned status %d", resp.StatusCode)
	}

	logger.Printf("Health check successful: Ollama is accessible")
	return nil
}
