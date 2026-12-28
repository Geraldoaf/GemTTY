package version

import "fmt"

// Values below can be overridden at build time via -ldflags "-X ...".
var (
	Version   = "0.1.1"
	Commit    = "dev"
	BuildDate = ""
)

// String returns a human-readable version string including commit hash when available.
func String() string {
	if Commit != "" && Commit != "dev" {
		return fmt.Sprintf("%s (%s)", Version, Commit)
	}
	return Version
}
