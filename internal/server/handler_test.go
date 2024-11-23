package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mdryaan/snoop/internal/storage"
	"github.com/stretchr/testify/assert"
)

func TestNewHandler_BasicRequest(t *testing.T) {
	store := storage.NewMemoryStore(10)
	h := NewHandler(HandlerConfig{
		MaxBody:      2048,
		ResponseCode: 200,
		Store:        store,
	})

	req := httptest.NewRequest("POST", "/webhook", strings.NewReader(`{"x":1}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
	assert.Equal(t, 1, store.Len())
	assert.Equal(t, "POST", store.All()[0].Method)
}

func TestNewHandler_IgnorePaths(t *testing.T) {
	store := storage.NewMemoryStore(10)
	h := NewHandler(HandlerConfig{
		MaxBody:      2048,
		ResponseCode: 200,
		IgnorePaths:  []string{"/health"},
		Store:        store,
	})

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
	assert.Equal(t, 0, store.Len())
}

func TestNewHandler_IgnorePaths_CaseInsensitive(t *testing.T) {
	store := storage.NewMemoryStore(10)
	h := NewHandler(HandlerConfig{
		MaxBody:      2048,
		ResponseCode: 200,
		IgnorePaths:  []string{"/Health"},
		Store:        store,
	})

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, 0, store.Len())
}

func TestNewHandler_CustomResponseCode(t *testing.T) {
	h := NewHandler(HandlerConfig{
		MaxBody:      2048,
		ResponseCode: 201,
	})

	req := httptest.NewRequest("POST", "/", strings.NewReader("{}"))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, 201, w.Code)
}

func TestNewHandler_CustomResponseBody(t *testing.T) {
	h := NewHandler(HandlerConfig{
		MaxBody:      2048,
		ResponseCode: 200,
		ResponseBody: `{"ok":true}`,
	})

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"ok"`)
}
