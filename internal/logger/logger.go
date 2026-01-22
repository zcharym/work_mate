package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

// Logger wraps the standard log.Logger with file output
type Logger struct {
	*log.Logger
	file   *os.File
	enabled bool
}

var (
	// Default logger instance
	defaultLogger *Logger
)

// Init initializes the logger with file output
func Init(logDir string, enabled bool) error {
	if !enabled {
		defaultLogger = &Logger{
			Logger:  log.New(io.Discard, "", 0),
			enabled: false,
		}
		return nil
	}

	// Create log directory if it doesn't exist
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %w", err)
	}

	// Create log file with timestamp
	timestamp := time.Now().Format("2006-01-02")
	logFile := filepath.Join(logDir, fmt.Sprintf("app-%s.log", timestamp))

	// Open log file in append mode
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	// Create multi-writer to write to both file and stdout
	multiWriter := io.MultiWriter(file, os.Stdout)

	// Create logger with timestamp and file/line info
	logger := log.New(multiWriter, "", log.LstdFlags|log.Lshortfile)

	defaultLogger = &Logger{
		Logger:  logger,
		file:    file,
		enabled: true,
	}

	// Log initialization
	defaultLogger.Printf("Logger initialized. Log file: %s", logFile)

	return nil
}

// GetAppDir returns the application directory path
// On all platforms: ~/.talus_workmate (or %USERPROFILE%\.talus_workmate on Windows)
func GetAppDir() (string, error) {
	// Use home directory for all platforms
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user home directory: %w", err)
	}
	
	baseDir := filepath.Join(homeDir, ".talus_workmate")
	return baseDir, nil
}

// GetLogDir returns the log directory path
func GetLogDir() (string, error) {
	appDir, err := GetAppDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(appDir, "log"), nil
}

// Close closes the log file
func Close() error {
	if defaultLogger != nil && defaultLogger.file != nil {
		return defaultLogger.file.Close()
	}
	return nil
}

// GetLogger returns the default logger instance
func GetLogger() *Logger {
	if defaultLogger == nil {
		// Return a no-op logger if not initialized
		return &Logger{
			Logger:  log.New(io.Discard, "", 0),
			enabled: false,
		}
	}
	return defaultLogger
}

// IsEnabled returns whether logging is enabled
func IsEnabled() bool {
	return defaultLogger != nil && defaultLogger.enabled
}

// Helper functions that use the default logger

// Printf logs a formatted message
func Printf(format string, v ...interface{}) {
	if defaultLogger != nil && defaultLogger.enabled {
		defaultLogger.Logger.Printf(format, v...)
	}
}

// Print logs a message
func Print(v ...interface{}) {
	if defaultLogger != nil && defaultLogger.enabled {
		defaultLogger.Logger.Print(v...)
	}
}

// Println logs a message with newline
func Println(v ...interface{}) {
	if defaultLogger != nil && defaultLogger.enabled {
		defaultLogger.Logger.Println(v...)
	}
}

// Fatal logs a message and exits
func Fatal(v ...interface{}) {
	if defaultLogger != nil && defaultLogger.enabled {
		defaultLogger.Logger.Fatal(v...)
	} else {
		log.Fatal(v...)
	}
}

// Fatalf logs a formatted message and exits
func Fatalf(format string, v ...interface{}) {
	if defaultLogger != nil && defaultLogger.enabled {
		defaultLogger.Logger.Fatalf(format, v...)
	} else {
		log.Fatalf(format, v...)
	}
}
