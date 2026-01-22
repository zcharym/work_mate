package ocr

import (
	"image"
	"testing"
)

func TestService(t *testing.T) {
	// Skip test if no Ollama instance is available
	skipIfNoOllama(t)

	cfg := Config{
		BaseURL: "http://localhost:11434",
		Model:   "devstral-small-2",
	}

	service := NewService(cfg)

	t.Run("HealthCheck", func(t *testing.T) {
		err := service.HealthCheck()
		if err != nil {
			t.Fatalf("Health check failed: %v", err)
		}
	})

	t.Run("ExtractTextFromImage", func(t *testing.T) {
		// Create a simple test image with text
		img := image.NewGray(image.Rect(0, 0, 100, 50))
		// Note: In real scenarios, this would be an actual screenshot
		// For now, we just test that the service doesn't crash

		_, err := service.ExtractText(img)
		// We expect this to fail since the image doesn't contain real text
		// but it should not crash
		if err == nil {
			t.Log("Note: OCR service processed the test image")
		}
	})
}

func TestBuildPrompt(t *testing.T) {
	service := &Service{}

	t.Run("LandscapeImageCode", func(t *testing.T) {
		// Create a wide image (>2x height)
		img := image.NewRGBA(image.Rect(0, 0, 200, 50))
		prompt := service.buildPrompt(img)

		if prompt == "" {
			t.Error("Expected non-empty prompt")
		}
	})

	t.Run("PortraitImage", func(t *testing.T) {
		// Create a tall image
		img := image.NewRGBA(image.Rect(0, 0, 50, 200))
		prompt := service.buildPrompt(img)

		if prompt == "" {
			t.Error("Expected non-empty prompt")
		}
	})
}

func TestPostProcessResponse(t *testing.T) {
	service := &Service{}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "RemoveCodeBlocks",
			input:    "```python\nprint('hello')\n```",
			expected: "print('hello')",
		},
		{
			name:     "RemoveMarkdown",
			input:    "**bold text**",
			expected: "bold text",
		},
		{
			name:     "RemoveExplanation",
			input:    "Here is the extracted text:\nHello World",
			expected: "Hello World",
		},
		{
			name:     "CleanFormatting",
			input:    "  text with spaces  ",
			expected: "text with spaces",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.postProcessResponse(tt.input)
			if result != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func skipIfNoOllama(t *testing.T) {
	t.Helper()

	// Check if Ollama is running
	service := NewService(Config{})
	if err := service.HealthCheck(); err != nil {
		t.Skipf("Skipping test - Ollama not available: %v", err)
	}
}
