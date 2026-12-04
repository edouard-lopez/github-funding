// Package cli parses the command line and runs the matching command.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/edouard-lopez/github-funding/internal/ansi"
	"github.com/edouard-lopez/github-funding/internal/funding"
	"github.com/edouard-lopez/github-funding/internal/plan"
	"github.com/edouard-lopez/github-funding/internal/report"
	"github.com/edouard-lopez/github-funding/internal/scan"
	"github.com/edouard-lopez/github-funding/internal/spinner"
)

// synopses lists each command's arguments and description in usage order.
var synopses = []struct {
	command     string
	args        string
	description string
}{
	{"validate", "FILE", "Validate a FUNDING.yml file against GitHub's documented format."},
	{"list", "OWNER [--funding FILE] [--diff] [--forks] [--no-color]", "List an owner's FUNDING.yml files and compare them with the global file."},
	{"remove", "OWNER (REPO... | --all) [--funding FILE] [--forks] [--yes]", "Open pull requests to remove selected repositories' redundant FUNDING.yml files."},
	{"apply", "OWNER --FLAG FILE|URL... [--yes]", "Publish default community health files, such as FUNDING.yml, to OWNER/.github."},
	{"version", "", "Print the github-funding version."},
	{"help", "", "Show command usage and flag help."},
}

var usage = func() string {
	var text strings.Builder
	text.WriteString("Remove and apply only preview changes unless --yes is set.\n\n")
	text.WriteString("Usage:\n")
	for _, s := range synopses {
		fmt.Fprintf(&text, "  %s\n    %s\n\n", synopsis(s.command), s.description)
	}
	text.WriteString("Run 'github-funding COMMAND -h' for the flags of a command.\n")
	return text.String()
}()

func synopsis(command string) string {
	for _, s := range synopses {
		if s.command == command {
			return strings.TrimSpace(command + " " + s.args)
		}
	}
	return command
}

// commandHelp documents a command and every flag of its flag set.
func commandHelp(flags *flag.FlagSet) string {
	var text strings.Builder
	for _, s := range synopses {
		if s.command == flags.Name() {
			fmt.Fprintf(&text, "%s\n\n", s.description)
			break
		}
	}
	fmt.Fprintf(&text, "Usage:\n  %s\n", synopsis(flags.Name()))
	if shown := documented(flags); hasFlags(shown) {
		text.WriteString("\nFlags:\n")
		shown.SetOutput(&text)
		shown.PrintDefaults()
	}
	return text.String()
}

// deprecatedMark starts the usage of a flag kept only for compatibility.
const deprecatedMark = "deprecated: "

// addDeprecatedAlias defines old as an alias of the flag current that help
// leaves out, and that warns on warn when used.
func addDeprecatedAlias(flags *flag.FlagSet, old, current string, warn io.Writer) {
	target := flags.Lookup(current).Value
	flags.Func(old, deprecatedMark+"use --"+current, func(value string) error {
		fmt.Fprintf(warn, "warning: --%s is deprecated, use --%s\n", old, current)
		return target.Set(value)
	})
}

// documented copies the flags help shows, leaving out deprecated ones.
func documented(flags *flag.FlagSet) *flag.FlagSet {
	shown := flag.NewFlagSet(flags.Name(), flag.ContinueOnError)
	flags.VisitAll(func(f *flag.Flag) {
		if !strings.HasPrefix(f.Usage, deprecatedMark) {
			shown.Var(f.Value, f.Name, f.Usage)
		}
	})
	return shown
}

func hasFlags(flags *flag.FlagSet) bool {
	found := false
	flags.VisitAll(func(*flag.Flag) { found = true })
	return found
}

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
	// Progress shows a spinner on Stderr, usually when Stderr is a terminal.
	Progress bool
}

var errUsage = errors.New("invalid usage")

// helpError carries the help text a user asked for with -h or help.
type helpError struct{ text string }

func (helpError) Error() string { return "help requested" }

// Run executes the command in args and returns the process exit code.
func Run(args []string, env Env) int {
	err := dispatch(args, env)
	var help helpError
	switch {
	case err == nil:
		return exitOK
	case errors.As(err, &help):
		fmt.Fprint(env.Stdout, help.text)
		return exitOK
	case errors.Is(err, errUsage):
		if err != errUsage { //nolint:errorlint // identity: only a wrapped errUsage has a reason to print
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
		return helpError{usage}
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
	positional, err := parseArgs(newFlagSet("validate"), args)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return errUsage
	}
	if _, err := readValidFunding(positional[0]); err != nil {
		return err
	}
	fmt.Fprintf(env.Stdout, "✔ valid: %s\n", positional[0])
	return nil
}

func runList(args []string, env Env) error {
	flags := newFlagSet("list")
	scanOpts := addScanFlags(flags, "compare forks instead of skipping them")
	addDeprecatedAlias(flags, "global", "funding", env.Stderr)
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

// whileSpinning runs work while a spinner shows message on Stderr, when Progress is on.
func (env Env) whileSpinning(message string, work func() error) error {
	if !env.Progress {
		return work()
	}
	stop := spinner.Start(env.Stderr, message)
	defer stop()
	return work()
}

// reportTimeSpent tells on Stderr how long command took since start.
func (env Env) reportTimeSpent(command string, start time.Time) {
	fmt.Fprintf(env.Stderr, "⏱ %s took %s\n", command, spinner.Elapsed(time.Since(start)))
}

func runRemove(args []string, env Env) error {
	flags := newFlagSet("remove")
	scanOpts := addScanFlags(flags, "allow removing from forks")
	addDeprecatedAlias(flags, "global", "funding", env.Stderr)
	all := flags.Bool("all", false, "remove every FUNDING.yml that is not archived or a skipped fork")
	yes := flags.Bool("yes", false, "apply the changes instead of previewing them")

	positional, err := parseArgs(flags, args)
	if err != nil {
		return err
	}
	if len(positional) == 0 {
		return errUsage
	}
	owner := positional[0]
	start := time.Now()
	result, err := scanOpts.scan(env, owner)
	if err != nil {
		return err
	}
	actions, err := plan.Removals(result, plan.Selection{Repos: positional[1:], All: *all})
	if err != nil {
		return err
	}
	if err := carryOut(actions, *yes, env); err != nil {
		return err
	}
	env.reportTimeSpent("remove", start)
	return nil
}

func runApply(args []string, env Env) error {
	flags := newFlagSet("apply")
	sources := addHealthFlags(flags)
	addDeprecatedAlias(flags, "global", "funding", env.Stderr)
	yes := flags.Bool("yes", false, "apply the changes instead of previewing them")

	positional, err := parseArgs(flags, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 || len(*sources) == 0 {
		return errUsage
	}
	files, err := sources.read()
	if err != nil {
		return err
	}
	owner := positional[0]
	start := time.Now()
	var state scan.GlobalState
	err = env.whileSpinning("Reading "+owner+"/"+scan.GlobalRepo, func() error {
		state, err = readCurrent(env.GitHub, owner, files)
		return err
	})
	if err != nil {
		return err
	}
	actions, err := plan.Apply(owner, state, files)
	if err != nil {
		return err
	}
	if err := carryOut(actions, *yes, env); err != nil {
		return err
	}
	env.reportTimeSpent("apply", start)
	return nil
}

// readCurrent fills each file's Current from the owner's .github repository,
// when it is public.
func readCurrent(gh scan.GitHub, owner string, files []plan.File) (scan.GlobalState, error) {
	state, _, err := scan.ReadGlobal(gh, owner)
	if err != nil || state == scan.GlobalMissing || state == scan.GlobalPrivate {
		return state, err
	}
	paths := make([]string, len(files))
	for i, file := range files {
		paths[i] = file.Path
	}
	current, err := scan.ReadGlobalFiles(gh, owner, paths)
	for i := range files {
		files[i].Current = current[files[i].Path]
	}
	return state, err
}

// carryOut applies the actions with --yes, and only previews them otherwise.
func carryOut(actions []plan.Action, yes bool, env Env) error {
	out := plan.Output{Writer: env.Stdout, Painter: ansi.Painter{Enabled: env.Color}}
	if !yes {
		plan.Preview(actions, out)
		return nil
	}
	return plan.Run(env.Changer, actions, out)
}

// scanFlags holds the flags list and remove share to tune a scan.
type scanFlags struct {
	funding      *string
	includeForks *bool
}

func addScanFlags(flags *flag.FlagSet, forksUsage string) scanFlags {
	return scanFlags{
		funding:      flags.String("funding", "", "`FILE` to compare with, instead of the owner's .github/FUNDING.yml"),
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
	return result, err
}

func newFlagSet(name string) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	return flags
}

// parseArgs parses flags and returns the positional arguments,
// or the command's help, or a usage error naming the bad flag.
func parseArgs(flags *flag.FlagSet, args []string) ([]string, error) {
	positional, err := parseInterspersed(flags, args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		return nil, helpError{commandHelp(flags)}
	case err != nil:
		return nil, fmt.Errorf("%w: %w", errUsage, err)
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
	if err := validateFunding(path, content); err != nil {
		return nil, err
	}
	return content, nil
}

func validateFunding(from string, content []byte) error {
	if errs := funding.Validate(content); len(errs) > 0 {
		return fmt.Errorf("%s is not a valid FUNDING.yml: %w", from, errors.Join(errs...))
	}
	return nil
}
