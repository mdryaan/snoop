package output

import (
	"bytes"
	"testing"
	"time"

	"github.com/mdryaan/snoop/internal/request"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrettyFormatter(t *testing.T) {
	tests := []struct {
		name     string
		cr       *request.CapturedRequest
		contains []string
	}{
		{
			name: "basic GET",
			cr: &request.CapturedRequest{
				ID:         "abc-123",
				Timestamp:  time.Date(2024, 11, 1, 12, 0, 0, 0, time.UTC),
				Method:     "GET",
				Path:       "/api/users",
				StatusCode: 200,
				BodySize:   0,
			},
			contains: []string{"GET", "/api/users", "200", "abc-123"},
		},
		{
			name: "POST with body",
			cr: &request.CapturedRequest{
				ID:         "def-456",
				Timestamp:  time.Date(2024, 11, 1, 12, 0, 0, 0, time.UTC),
				Method:     "POST",
				Path:       "/webhook",
				StatusCode: 201,
				Body:       `{"event":"push"}`,
				BodySize:   16,
			},
			contains: []string{"POST", "/webhook", "201", `"event"`, "push"},
		},
		{
			name: "with headers",
			cr: &request.CapturedRequest{
				ID:        "ghi-789",
				Timestamp: time.Now(),
				Method:    "DELETE",
				Path:      "/items/1",
				Headers:   map[string][]string{"X-Request-Id": {"xyz"}},
				BodySize:  0,
			},
			contains: []string{"DELETE", "/items/1", "X-Request-Id"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &PrettyFormatter{NoColor: true}
			var buf bytes.Buffer
			err := f.Format(&buf, tt.cr)
			require.NoError(t, err)

			out := buf.String()
			for _, s := range tt.contains {
				assert.Contains(t, out, s, "expected %q in output", s)
			}
		})
	}
}
