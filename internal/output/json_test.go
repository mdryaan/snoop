package output

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/mdryaan/snoop/internal/request"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sampleRequest() *request.CapturedRequest {
	return &request.CapturedRequest{
		ID:         "test-id",
		Timestamp:  time.Date(2024, 11, 1, 12, 0, 0, 0, time.UTC),
		Method:     "POST",
		Path:       "/webhook",
		StatusCode: 200,
		Body:       `{"event":"push"}`,
		BodySize:   16,
	}
}

func TestJSONFormatter(t *testing.T) {
	f := &JSONFormatter{}
	var buf bytes.Buffer
	cr := sampleRequest()

	err := f.Format(&buf, cr)
	require.NoError(t, err)

	var decoded request.CapturedRequest
	require.NoError(t, json.Unmarshal(buf.Bytes(), &decoded))
	assert.Equal(t, cr.ID, decoded.ID)
	assert.Equal(t, cr.Method, decoded.Method)
	assert.Equal(t, cr.Path, decoded.Path)
}
