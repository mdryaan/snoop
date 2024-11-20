// Package logger provides request logging implementations for snoop.
package logger

import "github.com/mdryaan/snoop/internal/request"

// Logger writes a captured request to some destination.
type Logger interface {
	Log(cr *request.CapturedRequest) error
}

// MultiLogger writes to multiple loggers in order, returning the first error.
type MultiLogger struct {
	loggers []Logger
}

// NewMultiLogger creates a MultiLogger that writes to all provided loggers.
func NewMultiLogger(loggers ...Logger) *MultiLogger {
	return &MultiLogger{loggers: loggers}
}

// Log writes cr to every underlying logger.
func (m *MultiLogger) Log(cr *request.CapturedRequest) error {
	for _, l := range m.loggers {
		if err := l.Log(cr); err != nil {
			return err
		}
	}
	return nil
}
