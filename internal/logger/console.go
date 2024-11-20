package logger

import (
	"fmt"
	"io"
	"os"

	"github.com/mdryaan/snoop/internal/output"
	"github.com/mdryaan/snoop/internal/request"
)

// ConsoleLogger formats and writes each request to an io.Writer (typically os.Stdout).
type ConsoleLogger struct {
	formatter output.Formatter
	w         io.Writer
}

// NewConsoleLogger creates a ConsoleLogger that writes to w using the given formatter.
func NewConsoleLogger(w io.Writer, formatter output.Formatter) *ConsoleLogger {
	if w == nil {
		w = os.Stdout
	}
	return &ConsoleLogger{formatter: formatter, w: w}
}

// Log writes cr to the console writer.
func (c *ConsoleLogger) Log(cr *request.CapturedRequest) error {
	if err := c.formatter.Format(c.w, cr); err != nil {
		return fmt.Errorf("console logger: %w", err)
	}
	return nil
}
