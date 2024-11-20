package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/mdryaan/snoop/internal/request"
)

// FileLogger appends each captured request as a JSON line (NDJSON) to a file.
type FileLogger struct {
	mu   sync.Mutex
	file *os.File
}

// NewFileLogger opens (or creates) a file at path for appending NDJSON records.
func NewFileLogger(path string) (*FileLogger, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("opening log file %q: %w", path, err)
	}
	return &FileLogger{file: f}, nil
}

// Log appends cr as a JSON line to the log file.
func (l *FileLogger) Log(cr *request.CapturedRequest) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	data, err := json.Marshal(cr)
	if err != nil {
		return fmt.Errorf("marshalling request: %w", err)
	}

	if _, err := fmt.Fprintf(l.file, "%s\n", data); err != nil {
		return fmt.Errorf("writing to log file: %w", err)
	}
	return nil
}

// Close closes the underlying file.
func (l *FileLogger) Close() error {
	return l.file.Close()
}
