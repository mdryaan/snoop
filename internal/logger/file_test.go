package logger

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/mdryaan/snoop/internal/request"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileLogger(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "snoop-log-*.ndjson")
	require.NoError(t, err)
	require.NoError(t, f.Close())

	fl, err := NewFileLogger(f.Name())
	require.NoError(t, err)

	requests := []*request.CapturedRequest{
		{ID: "r1", Method: "GET", Path: "/a", Timestamp: time.Now(), StatusCode: 200},
		{ID: "r2", Method: "POST", Path: "/b", Timestamp: time.Now(), StatusCode: 201},
	}

	for _, cr := range requests {
		require.NoError(t, fl.Log(cr))
	}
	require.NoError(t, fl.Close())

	file, err := os.Open(f.Name())
	require.NoError(t, err)
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var decoded []*request.CapturedRequest
	for scanner.Scan() {
		var cr request.CapturedRequest
		require.NoError(t, json.Unmarshal(scanner.Bytes(), &cr))
		decoded = append(decoded, &cr)
	}
	require.NoError(t, scanner.Err())

	require.Len(t, decoded, 2)
	assert.Equal(t, "r1", decoded[0].ID)
	assert.Equal(t, "r2", decoded[1].ID)
}
