package tray

import (
	"os"
	"path/filepath"

	"ollama-ocr/internal/logger"

	"github.com/getlantern/systray"
)

// Manager handles system tray functionality
type Manager struct {
	onOCR        func()
	onExit       func()
	iconData     []byte
	extractIcon  []byte
	exitIcon     []byte
}

// NewManager creates a new tray manager
func NewManager() *Manager {
	return &Manager{}
}

// SetOnOCR sets the callback for OCR action
func (m *Manager) SetOnOCR(callback func()) {
	m.onOCR = callback
}

// SetOnExit sets the callback for exit action
func (m *Manager) SetOnExit(callback func()) {
	m.onExit = callback
}

// Run starts the system tray
func (m *Manager) Run() error {
	// Load all icons
	m.loadIcons()

	systray.Run(m.onReady, m.onExit)
	return nil
}

// onReady is called when systray is ready
func (m *Manager) onReady() {
	// Set system tray icon if available
	if m.iconData != nil && len(m.iconData) > 0 {
		logger.Printf("Setting system tray icon, icon data size: %d bytes", len(m.iconData))
		systray.SetIcon(m.iconData)
		logger.Printf("System tray icon set successfully")
	}

	systray.SetTitle("Ollama OCR")
	systray.SetTooltip("Ollama OCR - Extract text from images in clipboard")

	// Add menu items with icons
	mOCR := systray.AddMenuItem("Extract Text (Alt+Shift+5)", "Extract text from clipboard image")
	if m.extractIcon != nil && len(m.extractIcon) > 0 {
		mOCR.SetIcon(m.extractIcon)
		logger.Printf("Extract menu item icon set")
	}

	mExit := systray.AddMenuItem("Exit", "Quit the application")
	if m.exitIcon != nil && len(m.exitIcon) > 0 {
		mExit.SetIcon(m.exitIcon)
		logger.Printf("Exit menu item icon set")
	}

	// Handle menu item clicks
	go func() {
		for {
			select {
			case <-mOCR.ClickedCh:
				if m.onOCR != nil {
					m.onOCR()
				}
			case <-mExit.ClickedCh:
				if m.onExit != nil {
					m.onExit()
				}
				systray.Quit()
				return
			}
		}
	}()
}

// getAssetsDir returns the assets directory path relative to the executable
func (m *Manager) getAssetsDir() string {
	// Get executable path to find assets relative to the binary
	execPath, err := os.Executable()
	if err != nil {
		logger.Printf("Failed to get executable path: %v", err)
		return ""
	}

	// Resolve symlinks and get absolute path
	execPath, err = filepath.EvalSymlinks(execPath)
	if err != nil {
		logger.Printf("Failed to resolve executable symlinks: %v", err)
		execPath, _ = os.Executable()
	}
	execPath, err = filepath.Abs(execPath)
	if err != nil {
		logger.Printf("Failed to get absolute executable path: %v", err)
		return ""
	}

	execDir := filepath.Dir(execPath)
	assetsDir := filepath.Join(execDir, "assets")
	logger.Printf("Assets directory: %s", assetsDir)
	return assetsDir
}

// loadIconFile loads an icon file from the assets directory
func (m *Manager) loadIconFile(filename string) []byte {
	assetsDir := m.getAssetsDir()
	if assetsDir == "" {
		// Fallback: try current working directory
		cwd, err := os.Getwd()
		if err == nil {
			assetsDir = filepath.Join(cwd, "assets")
		} else {
			assetsDir = "assets"
		}
	}

	iconPath := filepath.Join(assetsDir, filename)
	
	// Try multiple paths
	paths := []string{
		iconPath,
		filepath.Join(assetsDir, "..", "assets", filename),
		filepath.Join("assets", filename),
		filepath.Join("..", "assets", filename),
	}

	for _, path := range paths {
		if data, err := os.ReadFile(path); err == nil {
			if len(data) > 0 {
				logger.Printf("Icon loaded successfully from: %s (size: %d bytes)", path, len(data))
				return data
			} else {
				logger.Printf("Warning: Icon file is empty: %s", path)
			}
		} else if logger.IsEnabled() {
			logger.Printf("Failed to load icon from %s: %v", path, err)
		}
	}

	logger.Printf("Warning: Could not load icon file: %s", filename)
	return nil
}

// loadIcons loads all icons (system tray icon and menu item icons)
func (m *Manager) loadIcons() {
	// Load system tray icon (switch-camera.png)
	m.iconData = m.loadIconFile("switch-camera.png")
	
	// Load menu item icons
	m.extractIcon = m.loadIconFile("play.png")
	m.exitIcon = m.loadIconFile("log-out.png")
}

// Quit quits the system tray
func (m *Manager) Quit() {
	systray.Quit()
}
