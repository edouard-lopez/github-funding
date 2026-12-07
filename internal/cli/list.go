package cli

import (
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/edouard-lopez/github-funding/internal/report"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

func newListCommand(env Env) *cobra.Command {
	command := &cobra.Command{
		Use:               "list OWNER",
		Short:             "List an owner's FUNDING.yml files and compare them with the global file",
		Args:              usageArgs(cobra.ExactArgs(1)),
		ValidArgsFunction: completeOwner,
	}
	scanOpts := addScanFlags(command.Flags(), "compare forks instead of skipping them")
	addDeprecatedAlias(command.Flags(), "global", "funding", env.Stderr)
	showDiff := command.Flags().Bool("diff", false, "print a diff under each differing file")
	noColor := addNoColorFlag(command.Flags())
	command.RunE = func(_ *cobra.Command, args []string) error {
		env := env.colored(*noColor)
		owner := args[0]
		start := time.Now()
		result, err := scanOpts.scan(env, owner)
		if err != nil {
			return err
		}
		report.Render(env.Stdout, result, report.Options{Color: env.Color, ShowDiff: *showDiff})
		env.reportTimeSpent("list", start)
		return nil
	}
	return command
}

// scanFlags holds the flags list and remove share to tune a scan.
type scanFlags struct {
	funding      *string
	includeForks *bool
}

func addScanFlags(flags *pflag.FlagSet, forksUsage string) scanFlags {
	global := &argValue{typ: "FILE|URL"}
	flags.Var(global, "funding", "compare with it instead of the owner's .github/FUNDING.yml")
	return scanFlags{
		funding:      &global.value,
		includeForks: flags.Bool("forks", false, forksUsage),
	}
}

// scan reads the --funding file, if any, then scans the owner behind a spinner.
func (f scanFlags) scan(env Env, owner string) (scan.Result, error) {
	global, err := readOptionalFunding(*f.funding)
	if err != nil {
		return scan.Result{}, err
	}
	var result scan.Result
	err = env.whileSpinning("Scanning "+owner, func() (err error) {
		result, err = scan.Scan(env.GitHub, owner, scan.Options{Global: global, IncludeForks: *f.includeForks})
		return err
	})
	if errors.Is(err, scan.ErrNoGlobal) {
		return result, fmt.Errorf("%w: pass one with --funding", err)
	}
	return result, err
}
