package cli

import "runtime/debug"

// version is the module version for `go install`ed binaries, "(devel)" otherwise.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
