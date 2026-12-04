// Package cli parses the command line and runs the matching command.
package cli

import (
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/edouard-lopez/github-funding/internal/ansi"
	"github.com/edouard-lopez/github-funding/internal/plan"
	"github.com/edouard-lopez/github-funding/internal/scan"
	"github.com/edouard-lopez/github-funding/internal/spinner"
)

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

// carryOut applies the actions with --yes, and only previews them otherwise.
func carryOut(actions []plan.Action, yes bool, env Env) error {
	out := plan.Output{Writer: env.Stdout, Painter: ansi.Painter{Enabled: env.Color}}
	if !yes {
		plan.Preview(actions, out)
		return nil
	}
	return plan.Run(env.Changer, actions, out)
}
