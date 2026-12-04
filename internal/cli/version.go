package cli

import (
	"fmt"
	"runtime/debug"

	"github.com/spf13/cobra"
)

func newVersionCommand(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the github-funding version",
		Args:  usageArgs(cobra.NoArgs),
		Run: func(*cobra.Command, []string) {
			fmt.Fprintln(env.Stdout, "github-funding", version())
		},
	}
}

// releaseVersion is set by GoReleaser with -ldflags "-X", whose builds the
// Go toolchain does not stamp with the module version.
var releaseVersion string

// version is the release or `go install`ed module version, "(devel)" otherwise.
func version() string {
	if releaseVersion != "" {
		return releaseVersion
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
