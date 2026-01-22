package clipboard

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"ollama-ocr/internal/logger"
)

// Handler manages clipboard operations
type Handler struct {
	// Store temporary files path for Windows clipboard operations
	tempDir string
}

// NewHandler creates a new clipboard handler
func NewHandler() *Handler {
	tempDir := os.TempDir()
	return &Handler{
		tempDir: tempDir,
	}
}

// GetImage retrieves an image from the clipboard
func (h *Handler) GetImage() (image.Image, error) {
	// For Windows, we'll use PowerShell to get clipboard image
	// This saves clipboard content to a temporary PNG file and reads it back

	tempFile := filepath.Join(h.tempDir, "clipboard_image.png")
	logger.Printf("Attempting to get image from clipboard, temp file: %s", tempFile)

	// Clean up any existing temp file
	os.Remove(tempFile)

	// Use PowerShell to save clipboard image to file
	psScript := fmt.Sprintf(`
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
$clipboard = [System.Windows.Forms.Clipboard]::GetDataObject()
if ($clipboard.ContainsImage()) {
    $image = $clipboard.GetImage()
    $image.Save('%s', [System.Drawing.Imaging.ImageFormat]::Png)
    Write-Host "SUCCESS"
} else {
    Write-Host "NO_IMAGE"
}
`, tempFile)

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-STA", "-Command", psScript)
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Printf("PowerShell execution failed: %v, output: %s", err, string(output))
		return nil, fmt.Errorf("failed to execute PowerShell: %w", err)
	}

	result := strings.TrimSpace(string(output))
	if result == "NO_IMAGE" {
		logger.Printf("Clipboard does not contain an image")
		return nil, fmt.Errorf("no image found in clipboard")
	}
	if result != "SUCCESS" {
		logger.Printf("Failed to get image from clipboard, PowerShell returned: %s", result)
		return nil, fmt.Errorf("failed to get image from clipboard: %s", result)
	}

	logger.Printf("Clipboard image saved to temp file successfully")

	// Read the saved image
	file, err := os.Open(tempFile)
	if err != nil {
		logger.Printf("Failed to open temp image file: %v", err)
		return nil, fmt.Errorf("failed to open clipboard image: %w", err)
	}
	defer file.Close()

	img, err := png.Decode(file)
	if err != nil {
		logger.Printf("Failed to decode PNG image: %v", err)
		return nil, fmt.Errorf("failed to decode clipboard image: %w", err)
	}

	// Clean up temp file
	os.Remove(tempFile)

	bounds := img.Bounds()
	logger.Printf("Successfully decoded image: %dx%d pixels", bounds.Dx(), bounds.Dy())
	return img, nil
}

// SetText writes text to the clipboard
func (h *Handler) SetText(text string) error {
	// For Windows, use PowerShell to set clipboard text
	// We need to escape special characters properly
	logger.Printf("Setting text to clipboard, length: %d characters", len(text))
	escapedText := h.escapePowerShellString(text)

	psScript := fmt.Sprintf(`Add-Type -AssemblyName System.Windows.Forms
[System.Windows.Forms.Clipboard]::SetText(@"
%s
"@)`, escapedText)

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-STA", "-Command", psScript)
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Printf("Failed to set clipboard text: %v, output: %s", err, string(output))
		return fmt.Errorf("failed to set clipboard text: %w (output: %s)", err, string(output))
	}

	logger.Printf("Text successfully set to clipboard")
	return nil
}

// escapePowerShellString escapes special characters for PowerShell
func (h *Handler) escapePowerShellString(s string) string {
	// Basic escaping for PowerShell here-string
	// Replace "@ with "@"@ to prevent here-string termination
	s = h.replaceAllPatterns(s, `"@`, `"@"@`)

	return s
}

// replaceAllPatterns replaces patterns in string
func (h *Handler) replaceAllPatterns(s, old, new string) string {
	result := s
	for {
		oldLen := len(result)
		result = h.replacePattern(result, old, new)
		if len(result) == oldLen {
			break
		}
	}
	return result
}

// replacePattern replaces a pattern with a new string
func (h *Handler) replacePattern(s, old, new string) string {
	if old == "" {
		return s
	}

	var result string
	start := 0

	for i := 0; i <= len(s)-len(old); i++ {
		if s[i:i+len(old)] == old {
			result += s[start:i] + new
			start = i + len(old)
			i = start - 1
		}
	}

	result += s[start:]
	return result
}

// HasImage checks if clipboard contains an image
func (h *Handler) HasImage() bool {
	psScript := `
Add-Type -AssemblyName System.Windows.Forms
$clipboard = [System.Windows.Forms.Clipboard]::GetDataObject()
if ($clipboard.ContainsImage()) {
    Write-Host "TRUE"
} else {
    Write-Host "FALSE"
}
`

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-STA", "-Command", psScript)
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Printf("Error checking for clipboard image: %v", err)
		return false
	}

	hasImage := strings.TrimSpace(string(output)) == "TRUE"
	logger.Printf("Clipboard HasImage check: %v", hasImage)
	return hasImage
}

// HasText checks if clipboard contains text
func (h *Handler) HasText() bool {
	psScript := `
Add-Type -AssemblyName System.Windows.Forms
$clipboard = [System.Windows.Forms.Clipboard]::GetDataObject()
if ($clipboard.ContainsText()) {
    Write-Host "TRUE"
} else {
    Write-Host "FALSE"
}
`

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-STA", "-Command", psScript)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}

	return strings.TrimSpace(string(output)) == "TRUE"
}

// Clear clears the clipboard
func (h *Handler) Clear() error {
	psScript := `
Add-Type -AssemblyName System.Windows.Forms
[System.Windows.Forms.Clipboard]::Clear()
`

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-STA", "-Command", psScript)
	_, err := cmd.CombinedOutput()
	return err
}
