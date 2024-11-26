package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func TestServer_StartsAndResponds(t *testing.T) {
	port := freePort(t)
	h := NewHandler(HandlerConfig{MaxBody: 2048, ResponseCode: 200})
	srv := New(Config{Host: "127.0.0.1", Port: port}, h)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Run server in background; cancel to trigger shutdown.
	go func() {
		_ = srv.ListenAndServe()
	}()

	// Wait for server to be ready.
	addr := fmt.Sprintf("http://127.0.0.1:%d/ping", port)
	var resp *http.Response
	var err error
	for i := 0; i < 20; i++ {
		time.Sleep(50 * time.Millisecond)
		resp, err = http.Get(addr)
		if err == nil {
			break
		}
	}
	_ = ctx
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, 200, resp.StatusCode)
}

func TestWithRequestID_SetsHeader(t *testing.T) {
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	srv := New(Config{Host: "127.0.0.1", Port: 0}, inner)
	mux := srv.buildMux()

	w := &responseRecorder{header: make(http.Header)}
	r, _ := http.NewRequest("GET", "/", nil)
	mux.ServeHTTP(w, r)

	assert.NotEmpty(t, w.header.Get("X-Request-ID"))
}

type responseRecorder struct {
	header     http.Header
	statusCode int
}

func (r *responseRecorder) Header() http.Header        { return r.header }
func (r *responseRecorder) Write(b []byte) (int, error) { return len(b), nil }
func (r *responseRecorder) WriteHeader(code int)        { r.statusCode = code }
