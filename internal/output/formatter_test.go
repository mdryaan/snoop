package output

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		format  Format
		noColor bool
		wantT   interface{}
	}{
		{name: "pretty", format: FormatPretty, wantT: &PrettyFormatter{}},
		{name: "json", format: FormatJSON, wantT: &JSONFormatter{}},
		{name: "unknown falls back to pretty", format: "bogus", wantT: &PrettyFormatter{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := New(tt.format, tt.noColor)
			assert.IsType(t, tt.wantT, f)
		})
	}
}
