package logger

import (
	"errors"
	"testing"

	"github.com/mdryaan/snoop/internal/request"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recordLogger struct {
	calls []*request.CapturedRequest
	err   error
}

func (r *recordLogger) Log(cr *request.CapturedRequest) error {
	r.calls = append(r.calls, cr)
	return r.err
}

func TestMultiLogger(t *testing.T) {
	cr := &request.CapturedRequest{ID: "1"}
	a, b := &recordLogger{}, &recordLogger{}

	ml := NewMultiLogger(a, b)
	require.NoError(t, ml.Log(cr))

	assert.Len(t, a.calls, 1)
	assert.Len(t, b.calls, 1)
	assert.Equal(t, cr, a.calls[0])
}

func TestMultiLogger_StopsOnFirstError(t *testing.T) {
	cr := &request.CapturedRequest{ID: "2"}
	a := &recordLogger{err: errors.New("fail")}
	b := &recordLogger{}

	ml := NewMultiLogger(a, b)
	err := ml.Log(cr)
	assert.Error(t, err)
	assert.Len(t, b.calls, 0)
}
