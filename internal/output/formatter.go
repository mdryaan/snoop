// Package output provides formatters that render a CapturedRequest for display.
package output

import (
	"io"

	"github.com/mdryaan/snoop/internal/request"
)

// Formatter writes a CapturedRequest to an io.Writer in a specific format.
type Formatter interface {
	Format(w io.Writer, cr *request.CapturedRequest) error
}

// Format is the string type used to select a formatter.
type Format string

const (
	FormatPretty Format = "pretty"
	FormatJSON   Format = "json"
)

// New returns a Formatter for the given format string.
// Unknown formats fall back to pretty.
func New(f Format, noColor bool) Formatter {
	switch f {
	case FormatJSON:
		return &JSONFormatter{}
	default:
		return &PrettyFormatter{NoColor: noColor}
	}
}
