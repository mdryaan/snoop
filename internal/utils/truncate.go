package utils

import "unicode/utf8"

// Truncate shortens s to at most maxLen runes, appending "…" when truncated.
func Truncate(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= maxLen {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxLen-1]) + "…"
}

// TruncateBytes shortens b to at most maxBytes bytes, appending a truncation
// notice when the slice was cut.
func TruncateBytes(b []byte, maxBytes int64) ([]byte, bool) {
	if int64(len(b)) <= maxBytes {
		return b, false
	}
	return b[:maxBytes], true
}
