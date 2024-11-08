package request

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name        string
		method      string
		path        string
		body        string
		contentType string
		maxBody     int64
		checkFn     func(t *testing.T, cr *CapturedRequest)
	}{
		{
			name:   "GET no body",
			method: "GET",
			path:   "/hello?foo=bar",
			body:   "",
			checkFn: func(t *testing.T, cr *CapturedRequest) {
				assert.Equal(t, "GET", cr.Method)
				assert.Equal(t, "/hello", cr.Path)
				assert.Equal(t, []string{"bar"}, cr.Query["foo"])
				assert.Empty(t, cr.Body)
				assert.NotEmpty(t, cr.ID)
			},
		},
		{
			name:        "POST JSON body",
			method:      "POST",
			path:        "/webhook",
			body:        `{"event":"push"}`,
			contentType: "application/json",
			maxBody:     2048,
			checkFn: func(t *testing.T, cr *CapturedRequest) {
				assert.Equal(t, "POST", cr.Method)
				assert.Contains(t, cr.Body, "push")
				assert.Equal(t, int64(16), cr.BodySize)
			},
		},
		{
			name:    "body truncated",
			method:  "POST",
			path:    "/big",
			body:    strings.Repeat("a", 100),
			maxBody: 10,
			checkFn: func(t *testing.T, cr *CapturedRequest) {
				assert.Equal(t, "aaaaaaaaaa", cr.Body)
				assert.Equal(t, int64(11), cr.BodySize)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var bodyReader *strings.Reader
			if tt.body != "" {
				bodyReader = strings.NewReader(tt.body)
			} else {
				bodyReader = strings.NewReader("")
			}

			req := httptest.NewRequest(tt.method, tt.path, bodyReader)
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}

			maxBody := tt.maxBody
			if maxBody == 0 {
				maxBody = 2048
			}

			cr, err := Parse(req, maxBody)
			require.NoError(t, err)
			require.NotNil(t, cr)
			tt.checkFn(t, cr)
		})
	}
}

func TestParse_NilBody(t *testing.T) {
	req, _ := http.NewRequest("GET", "/", nil)
	cr, err := Parse(req, 2048)
	require.NoError(t, err)
	assert.Empty(t, cr.Body)
	assert.Equal(t, int64(0), cr.BodySize)
}
