package server

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mdryaan/snoop/internal/logger"
	"github.com/mdryaan/snoop/internal/request"
	"github.com/mdryaan/snoop/internal/storage"
)

// HandlerConfig contains all options that influence request handling.
type HandlerConfig struct {
	MaxBody      int64
	IgnorePaths  []string
	ResponseCode int
	ResponseBody string
	Logger       logger.Logger
	Store        storage.Store
}

// NewHandler returns an http.Handler that captures, logs, and stores every request.
func NewHandler(cfg HandlerConfig) http.Handler {
	ignorePaths := make(map[string]struct{}, len(cfg.IgnorePaths))
	for _, p := range cfg.IgnorePaths {
		ignorePaths[strings.ToLower(p)] = struct{}{}
	}

	maxBody := cfg.MaxBody
	if maxBody <= 0 {
		maxBody = 2048
	}

	responseCode := cfg.ResponseCode
	if responseCode == 0 {
		responseCode = http.StatusOK
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, skip := ignorePaths[strings.ToLower(r.URL.Path)]; skip {
			w.WriteHeader(responseCode)
			return
		}

		start := time.Now()
		rw := request.NewResponseWriter(w)

		cr, err := request.Parse(r, maxBody)
		if err != nil {
			http.Error(rw, fmt.Sprintf("snoop: failed to parse request: %v", err), http.StatusInternalServerError)
			return
		}

		if cfg.ResponseBody != "" {
			w.Header().Set("Content-Type", "application/json")
		}
		rw.WriteHeader(responseCode)
		if cfg.ResponseBody != "" {
			fmt.Fprint(rw, cfg.ResponseBody)
		}

		cr.Duration = time.Since(start)
		cr.StatusCode = rw.StatusCode

		if cfg.Store != nil {
			cfg.Store.Save(cr)
		}

		if cfg.Logger != nil {
			cfg.Logger.Log(cr)
		}
	})
}
