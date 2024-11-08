package request

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewResponseWriter(t *testing.T) {
	w := httptest.NewRecorder()
	rw := NewResponseWriter(w)
	assert.Equal(t, http.StatusOK, rw.StatusCode)
}

func TestResponseWriter_WriteHeader(t *testing.T) {
	tests := []struct {
		name string
		code int
		want int
	}{
		{name: "200", code: 200, want: 200},
		{name: "201", code: 201, want: 201},
		{name: "404", code: 404, want: 404},
		{name: "500", code: 500, want: 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			rw := NewResponseWriter(w)
			rw.WriteHeader(tt.code)
			assert.Equal(t, tt.want, rw.StatusCode)
			assert.Equal(t, tt.want, w.Code)
		})
	}
}
