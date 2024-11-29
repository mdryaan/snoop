package replay

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/mdryaan/snoop/internal/request"
)

// Options configures a replay run.
type Options struct {
	File       string
	TargetURL  string
	Delay      time.Duration
	Filter     string // if set, only replay requests with this method
}

// Result holds the outcome of replaying a single request.
type Result struct {
	RequestID  string
	Method     string
	Path       string
	StatusCode int
	Err        error
}

// Replayer reads saved requests from an NDJSON file and sends them to a target.
type Replayer struct {
	opts   Options
	client *http.Client
}

// NewReplayer creates a Replayer with the given options.
func NewReplayer(opts Options) *Replayer {
	return &Replayer{
		opts:   opts,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// Run reads the NDJSON file and replays each matching request.
func (r *Replayer) Run() ([]Result, error) {
	f, err := os.Open(r.opts.File)
	if err != nil {
		return nil, fmt.Errorf("opening replay file %q: %w", r.opts.File, err)
	}
	defer f.Close()

	var results []Result
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var cr request.CapturedRequest
		if err := json.Unmarshal(line, &cr); err != nil {
			return nil, fmt.Errorf("parsing NDJSON line: %w", err)
		}

		if r.opts.Filter != "" && !strings.EqualFold(cr.Method, r.opts.Filter) {
			continue
		}

		res := r.replay(&cr)
		results = append(results, res)

		if r.opts.Delay > 0 {
			time.Sleep(r.opts.Delay)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanning replay file: %w", err)
	}

	return results, nil
}

func (r *Replayer) replay(cr *request.CapturedRequest) Result {
	res := Result{
		RequestID: cr.ID,
		Method:    cr.Method,
		Path:      cr.Path,
	}

	req, err := BuildHTTPRequest(cr, r.opts.TargetURL)
	if err != nil {
		res.Err = err
		return res
	}

	resp, err := r.client.Do(req)
	if err != nil {
		res.Err = fmt.Errorf("executing replay request: %w", err)
		return res
	}
	defer resp.Body.Close()

	res.StatusCode = resp.StatusCode
	return res
}
