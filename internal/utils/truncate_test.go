package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTruncate(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		maxLen int
		want   string
	}{
		{name: "no truncation needed", s: "hello", maxLen: 10, want: "hello"},
		{name: "exact length", s: "hello", maxLen: 5, want: "hello"},
		{name: "truncated", s: "hello world", maxLen: 8, want: "hello w…"},
		{name: "zero maxLen", s: "hello", maxLen: 0, want: ""},
		{name: "empty string", s: "", maxLen: 5, want: ""},
		{name: "unicode", s: "héllo wörld", maxLen: 7, want: "héllo …"},
		{name: "maxLen 1", s: "hello", maxLen: 1, want: "…"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Truncate(tt.s, tt.maxLen))
		})
	}
}

func TestTruncateBytes(t *testing.T) {
	tests := []struct {
		name      string
		b         []byte
		maxBytes  int64
		want      []byte
		truncated bool
	}{
		{name: "no truncation", b: []byte("hello"), maxBytes: 10, want: []byte("hello"), truncated: false},
		{name: "exact", b: []byte("hello"), maxBytes: 5, want: []byte("hello"), truncated: false},
		{name: "truncated", b: []byte("hello world"), maxBytes: 5, want: []byte("hello"), truncated: true},
		{name: "empty", b: []byte{}, maxBytes: 5, want: []byte{}, truncated: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, truncated := TruncateBytes(tt.b, tt.maxBytes)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.truncated, truncated)
		})
	}
}
