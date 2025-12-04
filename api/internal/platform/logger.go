package platform

import (
	"log/slog"
	"os"
)

// NewLogger creates a new structured logger.
func NewLogger() *slog.Logger {
	// For now, we'll use a simple JSON handler.
	// In a real application, you might configure different handlers
	// based on environment (e.g., text for development, JSON for production).
	return slog.New(slog.NewJSONHandler(os.Stdout, nil))
}
