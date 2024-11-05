// Package utils provides general-purpose helper utilities.
package utils

import (
	"io"
	"os"

	"github.com/mattn/go-isatty"
)

// IsTTY returns true when w is a real terminal (not a pipe or file redirect).
func IsTTY(w io.Writer) bool {
	if f, ok := w.(*os.File); ok {
		return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
	}
	return false
}
