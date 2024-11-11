package request

import (
	"net/http"
	"strings"
)

// sensitiveHeaders lists header names whose values are masked in output.
var sensitiveHeaders = map[string]struct{}{
	"authorization": {},
	"cookie":        {},
	"set-cookie":    {},
	"x-api-key":     {},
}

// SanitizeHeaders returns a copy of the headers map with sensitive values masked.
func SanitizeHeaders(h http.Header) map[string][]string {
	out := make(map[string][]string, len(h))
	for k, v := range h {
		if _, sensitive := sensitiveHeaders[strings.ToLower(k)]; sensitive {
			masked := make([]string, len(v))
			for i := range v {
				masked[i] = "[REDACTED]"
			}
			out[k] = masked
		} else {
			cp := make([]string, len(v))
			copy(cp, v)
			out[k] = cp
		}
	}
	return out
}
