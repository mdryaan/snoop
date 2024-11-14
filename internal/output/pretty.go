package output

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/fatih/color"
	"github.com/mdryaan/snoop/internal/request"
	"github.com/mdryaan/snoop/internal/utils"
)

// PrettyFormatter renders a CapturedRequest as colorized, human-readable text.
type PrettyFormatter struct {
	NoColor bool
}

// Format writes a formatted, bordered representation of cr to w.
func (f *PrettyFormatter) Format(w io.Writer, cr *request.CapturedRequest) error {
	if f.NoColor {
		color.NoColor = true
	}

	methodColor := methodColorFunc(cr.Method)
	statusColor := statusColorFunc(cr.StatusCode)

	sep := color.New(color.FgHiBlack).SprintFunc()
	label := color.New(color.FgCyan, color.Bold).SprintFunc()
	dim := color.New(color.FgHiBlack).SprintFunc()

	line := sep(strings.Repeat("─", 60))

	fmt.Fprintln(w, line)
	fmt.Fprintf(w, " %s  %s  %s  %s\n",
		methodColor(fmt.Sprintf("%-7s", cr.Method)),
		cr.Path,
		statusColor(fmt.Sprintf("[%d]", cr.StatusCode)),
		dim(utils.FormatDuration(cr.Duration)),
	)
	fmt.Fprintf(w, " %s %s   %s %s\n",
		dim("ID:"), cr.ID,
		dim("Time:"), cr.Timestamp.Format("2006-01-02 15:04:05 UTC"),
	)

	if len(cr.Query) > 0 {
		fmt.Fprintf(w, "\n %s\n", label("Query Parameters"))
		keys := sortedKeys(cr.Query)
		for _, k := range keys {
			for _, v := range cr.Query[k] {
				fmt.Fprintf(w, "   %s = %s\n", dim(k), v)
			}
		}
	}

	if len(cr.Headers) > 0 {
		fmt.Fprintf(w, "\n %s\n", label("Headers"))
		keys := sortedKeys(cr.Headers)
		for _, k := range keys {
			fmt.Fprintf(w, "   %s: %s\n", dim(k), strings.Join(cr.Headers[k], ", "))
		}
	}

	if cr.Body != "" {
		fmt.Fprintf(w, "\n %s  %s\n", label("Body"), dim(fmt.Sprintf("(%s)", utils.FormatBytes(cr.BodySize))))
		for _, line := range strings.Split(cr.Body, "\n") {
			fmt.Fprintf(w, "   %s\n", line)
		}
	}

	fmt.Fprintln(w, line)
	return nil
}

func methodColorFunc(method string) func(a ...interface{}) string {
	c := color.New()
	switch method {
	case "GET":
		c = color.New(color.FgGreen, color.Bold)
	case "POST":
		c = color.New(color.FgBlue, color.Bold)
	case "PUT", "PATCH":
		c = color.New(color.FgYellow, color.Bold)
	case "DELETE":
		c = color.New(color.FgRed, color.Bold)
	default:
		c = color.New(color.FgMagenta, color.Bold)
	}
	return c.SprintFunc()
}

func statusColorFunc(code int) func(a ...interface{}) string {
	c := color.New()
	switch {
	case code < 300:
		c = color.New(color.FgGreen)
	case code < 400:
		c = color.New(color.FgYellow)
	case code < 500:
		c = color.New(color.FgRed)
	default:
		c = color.New(color.FgHiRed, color.Bold)
	}
	return c.SprintFunc()
}

func sortedKeys(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
