package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Config holds the HTTP server bind configuration.
type Config struct {
	Host string
	Port int
}

// Server wraps an http.Server with graceful shutdown support.
type Server struct {
	cfg     Config
	handler http.Handler
}

// New creates a Server with the given configuration and handler.
func New(cfg Config, handler http.Handler) *Server {
	return &Server{cfg: cfg, handler: handler}
}

// ListenAndServe starts the HTTP server and blocks until SIGINT or SIGTERM is received,
// then gracefully shuts down with a 10-second timeout.
func (s *Server) ListenAndServe() error {
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mux := s.buildMux()
	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("http server: %w", err)
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		return nil
	}
}

func (s *Server) buildMux() http.Handler {
	var h http.Handler = s.handler
	h = WithRequestID(h)
	return h
}
