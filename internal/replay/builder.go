// Package replay provides functionality to re-send captured requests to a target URL.
package replay

import (
	"bytes"
	"fmt"
	"net/http"

	"github.com/mdryaan/snoop/internal/request"
)

// BuildHTTPRequest constructs an *http.Request from a CapturedRequest,
// directing it at the given target base URL.
func BuildHTTPRequest(cr *request.CapturedRequest, targetBase string) (*http.Request, error) {
	url := targetBase + cr.Path
	if len(cr.Query) > 0 {
		url += "?" + buildQuery(cr.Query)
	}

	var body *bytes.Buffer
	if cr.Body != "" {
		body = bytes.NewBufferString(cr.Body)
	} else {
		body = &bytes.Buffer{}
	}

	req, err := http.NewRequest(cr.Method, url, body)
	if err != nil {
		return nil, fmt.Errorf("building replay request: %w", err)
	}

	for k, vals := range cr.Headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}

	return req, nil
}

func buildQuery(params map[string][]string) string {
	var buf bytes.Buffer
	first := true
	for k, vals := range params {
		for _, v := range vals {
			if !first {
				buf.WriteByte('&')
			}
			buf.WriteString(k)
			buf.WriteByte('=')
			buf.WriteString(v)
			first = false
		}
	}
	return buf.String()
}
