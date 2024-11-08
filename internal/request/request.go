// Package request defines the CapturedRequest type and related helpers.
package request

import (
	"net/http"
	"time"
)

// CapturedRequest is the fully parsed, sanitized representation of one HTTP request.
type CapturedRequest struct {
	ID          string              `json:"id"`
	Timestamp   time.Time           `json:"timestamp"`
	Method      string              `json:"method"`
	Path        string              `json:"path"`
	Query       map[string][]string `json:"query,omitempty"`
	Headers     map[string][]string `json:"headers,omitempty"`
	Body        string              `json:"body,omitempty"`
	BodySize    int64               `json:"body_size"`
	ContentType string              `json:"content_type"`
	RemoteAddr  string              `json:"remote_addr"`
	Duration    time.Duration       `json:"duration"`
	StatusCode  int                 `json:"status_code"`
}

// ResponseWriter wraps http.ResponseWriter to capture the status code.
type ResponseWriter struct {
	http.ResponseWriter
	StatusCode int
}

// NewResponseWriter returns a ResponseWriter defaulting to 200.
func NewResponseWriter(w http.ResponseWriter) *ResponseWriter {
	return &ResponseWriter{ResponseWriter: w, StatusCode: http.StatusOK}
}

// WriteHeader captures the status code and delegates to the underlying writer.
func (rw *ResponseWriter) WriteHeader(code int) {
	rw.StatusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
