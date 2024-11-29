package replay

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/mdryaan/snoop/internal/request"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeNDJSON(t *testing.T, requests []*request.CapturedRequest) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "replay-*.ndjson")
	require.NoError(t, err)

	for _, cr := range requests {
		line, _ := json.Marshal(cr)
		f.Write(line)
		f.WriteString("\n")
	}
	require.NoError(t, f.Close())
	return f.Name()
}

func TestReplayer_Run(t *testing.T) {
	var received []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = append(received, r.Method+" "+r.URL.Path)
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	requests := []*request.CapturedRequest{
		{ID: "1", Method: "GET", Path: "/a", StatusCode: 200, Timestamp: time.Now()},
		{ID: "2", Method: "POST", Path: "/b", StatusCode: 200, Timestamp: time.Now(), Body: `{}`},
	}
	file := writeNDJSON(t, requests)

	r := NewReplayer(Options{File: file, TargetURL: ts.URL})
	results, err := r.Run()
	require.NoError(t, err)
	assert.Len(t, results, 2)
	assert.Contains(t, received, "GET /a")
	assert.Contains(t, received, "POST /b")
}

func TestReplayer_Filter(t *testing.T) {
	var count int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	requests := []*request.CapturedRequest{
		{ID: "1", Method: "GET", Path: "/a", StatusCode: 200, Timestamp: time.Now()},
		{ID: "2", Method: "POST", Path: "/b", StatusCode: 200, Timestamp: time.Now()},
		{ID: "3", Method: "GET", Path: "/c", StatusCode: 200, Timestamp: time.Now()},
	}
	file := writeNDJSON(t, requests)

	r := NewReplayer(Options{File: file, TargetURL: ts.URL, Filter: "POST"})
	results, err := r.Run()
	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, 1, count)
}

func TestBuildHTTPRequest(t *testing.T) {
	cr := &request.CapturedRequest{
		Method: "POST",
		Path:   "/test",
		Headers: map[string][]string{
			"Content-Type": {"application/json"},
		},
		Body: `{"hello":"world"}`,
	}

	req, err := BuildHTTPRequest(cr, "http://localhost:9000")
	require.NoError(t, err)
	assert.Equal(t, "POST", req.Method)
	assert.Equal(t, "http://localhost:9000/test", req.URL.String())
	assert.Equal(t, "application/json", req.Header.Get("Content-Type"))
}
