package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/mdryaan/snoop/internal/request"
)

// JSONFormatter writes a CapturedRequest as indented JSON.
type JSONFormatter struct{}

// Format serialises cr as pretty-printed JSON and writes it to w.
func (f *JSONFormatter) Format(w io.Writer, cr *request.CapturedRequest) error {
	data, err := json.MarshalIndent(cr, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling request to JSON: %w", err)
	}
	_, err = fmt.Fprintf(w, "%s\n", data)
	return err
}
