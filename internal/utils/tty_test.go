package utils

import (
	"bytes"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsTTY(t *testing.T) {
	tests := []struct {
		name string
		w    func() interface{ Write([]byte) (int, error) }
		want bool
	}{
		{
			name: "bytes.Buffer is not a tty",
			w:    func() interface{ Write([]byte) (int, error) } { return &bytes.Buffer{} },
			want: false,
		},
		{
			name: "os.Stderr may or may not be a tty in tests",
			w:    func() interface{ Write([]byte) (int, error) } { return os.Stderr },
			// We can't assert a fixed value; just ensure it doesn't panic.
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := tt.w()
			if f, ok := w.(*os.File); ok {
				// For os.File, just check it doesn't panic.
				_ = IsTTY(f)
				return
			}
			if buf, ok := w.(*bytes.Buffer); ok {
				assert.Equal(t, tt.want, IsTTY(buf))
			}
		})
	}
}
