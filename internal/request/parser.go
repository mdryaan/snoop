package request

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Parse builds a CapturedRequest from an incoming http.Request.
// It reads at most maxBody bytes of the request body.
func Parse(r *http.Request, maxBody int64) (*CapturedRequest, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return nil, fmt.Errorf("generating request ID: %w", err)
	}

	body, bodySize, err := readBody(r, maxBody)
	if err != nil {
		return nil, fmt.Errorf("reading body: %w", err)
	}

	ct := r.Header.Get("Content-Type")
	formattedBody := formatBody(body, ct)

	query := make(map[string][]string)
	for k, v := range r.URL.Query() {
		query[k] = v
	}

	headers := SanitizeHeaders(r.Header)

	return &CapturedRequest{
		ID:          id.String(),
		Timestamp:   time.Now().UTC(),
		Method:      r.Method,
		Path:        r.URL.Path,
		Query:       query,
		Headers:     headers,
		Body:        formattedBody,
		BodySize:    bodySize,
		ContentType: ct,
		RemoteAddr:  r.RemoteAddr,
		StatusCode:  http.StatusOK,
	}, nil
}

func readBody(r *http.Request, maxBody int64) (string, int64, error) {
	if r.Body == nil {
		return "", 0, nil
	}
	defer r.Body.Close()

	lr := io.LimitReader(r.Body, maxBody+1)
	data, err := io.ReadAll(lr)
	if err != nil {
		return "", 0, fmt.Errorf("reading body bytes: %w", err)
	}

	size := int64(len(data))
	truncated := size > maxBody
	if truncated {
		data = data[:maxBody]
	}

	return string(data), size, nil
}

func formatBody(body, contentType string) string {
	if body == "" {
		return ""
	}
	if isJSON(contentType) || looksLikeJSON(body) {
		pretty, err := prettyJSON([]byte(body))
		if err == nil {
			return pretty
		}
	}
	return body
}

func isJSON(ct string) bool {
	ct = strings.ToLower(ct)
	return strings.Contains(ct, "application/json")
}

func looksLikeJSON(s string) bool {
	s = strings.TrimSpace(s)
	return (strings.HasPrefix(s, "{") || strings.HasPrefix(s, "["))
}

func prettyJSON(data []byte) (string, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, data, "", "  "); err != nil {
		return "", err
	}
	return buf.String(), nil
}
