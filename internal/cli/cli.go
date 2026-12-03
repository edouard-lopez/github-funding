// Package cli parses the command line and runs the matching command.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"

	"github.com/edouard-lopez/github-funding/internal/funding"
	"github.com/edouard-lopez/github-funding/internal/plan"
	"github.com/edouard-lopez/github-funding/internal/report"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

const usage = `usage:
  github-funding validate FILE
  github-funding list OWNER [--global FILE] [--diff] [--forks] [--no-color]
  github-funding remove OWNER (REPO... | --all) [--global FILE] [--forks] [--yes]
  github-funding apply OWNER --global FILE [--yes]
  github-funding version

remove and apply only preview changes unless --yes is set.
`

// Exit codes.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// Env holds what the commands need from the outside world.
type Env struct {
	GitHub  scan.GitHub
	Changer plan.Changer
	Stdout  io.Writer
	Stderr  io.Writer
	// Color enables ANSI colors, usually when Stdout is a terminal.
	Color bool
}

var (
	errUsage = errors.New("invalid usage")
	errHelp  = errors.New("help requested")
)

// Run executes the command in args and returns the process exit code.
func Run(args []string, env Env) int {
	err := dispatch(args, env)
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, errHelp):
		fmt.Fprint(env.Stdout, usage)
		return exitOK
	case errors.Is(err, errUsage):
		if err != errUsage {
			fmt.Fprintln(env.Stderr, "error:", err)
		}
		fmt.Fprint(env.Stderr, usage)
		return exitUsage
	default:
		fmt.Fprintln(env.Stderr, "error:", err)
		return exitError
	}
}

func dispatch(args []string, env Env) error {
	if len(args) == 0 {
		return errUsage
	}
	switch args[0] {
	case "help", "-h", "--help":
		return errHelp
	case "version":
		fmt.Fprintln(env.Stdout, "github-funding", version())
		return nil
	case "validate":
		return runValidate(args[1:], env)
	case "list":
		return runList(args[1:], env)
	case "remove":
		return runRemove(args[1:], env)
	case "apply":
		return runApply(args[1:], env)
	default:
		return errUsage
	}
}

func runValidate(args []string, env Env) error {
	if len(args) != 1 {
		return errUsage
	}
	if _, err := readValidFunding(args[0]); err != nil {
		return err
	}
	fmt.Fprintf(env.Stdout, "✔ valid: %s\n", args[0])
	return nil
}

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
	result, err := scanOpts.scan(env.GitHub, positional[0])
	if err != nil {
		return err
	}
	report.Render(env.Stdout, result, report.Options{Color: env.Color && !*noColor, ShowDiff: *showDiff})
	return nil
}

func runRemove(args []string, env Env) error {
	flags := newFlagSet("remove")
	scanOpts := addScanFlags(flags, "allow removing from forks")
	all := flags.Bool("all", false, "remove every FUNDING.yml that is not archived or a skipped fork")
	yes := flags.Bool("yes", false, "apply the changes instead of previewing them")

	positional, err := parseArgs(flags, args)
	if err != nil {
		return err
	}
	if len(positional) == 0 {
		return errUsage
	}
	result, err := scanOpts.scan(env.GitHub, positional[0])
	if err != nil {
		return err
	}
	actions, err := plan.Removals(result, plan.Selection{Repos: positional[1:], All: *all})
	if err != nil {
		return err
	}
	return carryOut(actions, *yes, env)
}

func runApply(args []string, env Env) error {
	flags := newFlagSet("apply")
	globalPath := flags.String("global", "", "FUNDING.yml to publish in the owner's .github repository")
	yes := flags.Bool("yes", false, "apply the changes instead of previewing them")

	positional, err := parseArgs(flags, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 || *globalPath == "" {
		return errUsage
	}
	desired, err := readValidFunding(*globalPath)
	if err != nil {
		return err
	}
	owner := positional[0]
	state, current, err := scan.ReadGlobal(env.GitHub, owner)
	if err != nil {
		return err
	}
	actions, err := plan.Apply(owner, state, current, desired)
	if err != nil {
		return err
	}
	return carryOut(actions, *yes, env)
}

// carryOut applies the actions with --yes, and only previews them otherwise.
func carryOut(actions []plan.Action, yes bool, env Env) error {
	if !yes {
		plan.Preview(actions, env.Stdout)
		return nil
	}
	return plan.Run(env.Changer, actions, env.Stdout)
}

// scanFlags holds the flags list and remove share to tune a scan.
type scanFlags struct {
	globalPath   *string
	includeForks *bool
}

func addScanFlags(flags *flag.FlagSet, forksUsage string) scanFlags {
	return scanFlags{
		globalPath:   flags.String("global", "", "FUNDING.yml to compare with, instead of the owner's .github one"),
		includeForks: flags.Bool("forks", false, forksUsage),
	}
}

// scan reads the --global file, if any, then scans the owner.
func (f scanFlags) scan(gh scan.GitHub, owner string) (scan.Result, error) {
	global, err := readOptionalFunding(*f.globalPath)
	if err != nil {
		return scan.Result{}, err
	}
	return scan.Scan(gh, owner, scan.Options{Global: global, IncludeForks: *f.includeForks})
}

func newFlagSet(name string) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	return flags
}

// parseArgs parses flags and returns the positional arguments,
// or errHelp, or a usage error naming the bad flag.
func parseArgs(flags *flag.FlagSet, args []string) ([]string, error) {
	positional, err := parseInterspersed(flags, args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		return nil, errHelp
	case err != nil:
		return nil, fmt.Errorf("%w: %v", errUsage, err)
	default:
		return positional, nil
	}
}

// parseInterspersed accepts flags before and after positional arguments.
func parseInterspersed(flags *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := flags.Parse(args); err != nil {
			return nil, err
		}
		args = flags.Args()
		if len(args) == 0 {
			return positional, nil
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
}

// version is the module version for `go install`ed binaries, "(devel)" otherwise.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

// readOptionalFunding returns nil when no path is given.
func readOptionalFunding(path string) ([]byte, error) {
	if path == "" {
		return nil, nil
	}
	return readValidFunding(path)
}

func readValidFunding(path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if errs := funding.Validate(content); len(errs) > 0 {
		return nil, fmt.Errorf("%s is not a valid FUNDING.yml: %w", path, errors.Join(errs...))
	}
	return content, nil
}
