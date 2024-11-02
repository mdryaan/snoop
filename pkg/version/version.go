// Package version provides build version information for snoop.
package version

// Build-time variables injected via ldflags.
var (
	Version   = "dev"
	Commit    = "none"
	BuildDate = "unknown"
)

// Info holds the complete version information for a snoop build.
type Info struct {
	Version   string
	Commit    string
	BuildDate string
}

// Get returns the current version information.
func Get() Info {
	return Info{
		Version:   Version,
		Commit:    Commit,
		BuildDate: BuildDate,
	}
}
