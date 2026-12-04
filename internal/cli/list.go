package cli

import (
	"flag"
	"time"

	"github.com/edouard-lopez/github-funding/internal/report"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

func runList(args []string, env Env) error {
	flags := newFlagSet("list")
	scanOpts := addScanFlags(flags, "compare forks instead of skipping them")
	showDiff := flags.Bool("diff", false, "print a diff under each differing file")
	noColor := flags.Bool("no-color", false, "disable colors")

	positional, err := parseArgs(flags, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return errUsage
	}
	owner := positional[0]
	start := time.Now()
	result, err := scanOpts.scan(env, owner)
	if err != nil {
		return err
	}
	report.Render(env.Stdout, result, report.Options{Color: env.Color && !*noColor, ShowDiff: *showDiff})
	env.reportTimeSpent("list", start)
	return nil
}

// scanFlags holds the flags list and remove share to tune a scan.
type scanFlags struct {
	globalPath   *string
	includeForks *bool
}

func addScanFlags(flags *flag.FlagSet, forksUsage string) scanFlags {
	return scanFlags{
		globalPath:   flags.String("global", "", "`FILE` to compare with, instead of the owner's .github/FUNDING.yml"),
		includeForks: flags.Bool("forks", false, forksUsage),
	}
}

// scan reads the --global file, if any, then scans the owner behind a spinner.
func (f scanFlags) scan(env Env, owner string) (scan.Result, error) {
	global, err := readOptionalFunding(*f.globalPath)
	if err != nil {
		return scan.Result{}, err
	}
	var result scan.Result
	err = env.whileSpinning("Scanning "+owner, func() (err error) {
		result, err = scan.Scan(env.GitHub, owner, scan.Options{Global: global, IncludeForks: *f.includeForks})
		return err
	})
	return result, err
}
