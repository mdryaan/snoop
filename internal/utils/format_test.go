package utils

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name string
		d    time.Duration
		want string
	}{
		{name: "microseconds", d: 500 * time.Microsecond, want: "500µs"},
		{name: "milliseconds", d: 1500 * time.Microsecond, want: "1.50ms"},
		{name: "round ms", d: 250 * time.Millisecond, want: "250.00ms"},
		{name: "seconds", d: 1500 * time.Millisecond, want: "1.500s"},
		{name: "many seconds", d: 10 * time.Second, want: "10.000s"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, FormatDuration(tt.d))
		})
	}
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		name string
		n    int64
		want string
	}{
		{name: "bytes", n: 512, want: "512 B"},
		{name: "kilobytes", n: 1024, want: "1.0 KB"},
		{name: "megabytes", n: 1024 * 1024, want: "1.0 MB"},
		{name: "zero", n: 0, want: "0 B"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, FormatBytes(tt.n))
		})
	}
}
