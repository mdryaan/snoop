package logger

import (
	"bytes"
	"testing"
	"time"

	"github.com/mdryaan/snoop/internal/output"
	"github.com/mdryaan/snoop/internal/request"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConsoleLogger(t *testing.T) {
	cr := &request.CapturedRequest{
		ID:         "test-1",
		Timestamp:  time.Now(),
		Method:     "GET",
		Path:       "/hello",
		StatusCode: 200,
	}

	var buf bytes.Buffer
	f := output.New(output.FormatPretty, true)
	cl := NewConsoleLogger(&buf, f)

	err := cl.Log(cr)
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "GET")
	assert.Contains(t, buf.String(), "/hello")
}
