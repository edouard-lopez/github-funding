// Package cli parses the command line and runs the matching command.
package cli

import (
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"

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

// Run executes the command in args and returns the process exit code.
func Run(args []string, env Env) int {
	root := newRootCommand(env)
	root.SetArgs(args)
	root.SetOut(env.Stdout)
	root.SetErr(env.Stderr)
	command, err := root.ExecuteC()
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, errUsage):
		if err != errUsage { //nolint:errorlint // identity: only a wrapped errUsage has a reason to print
			fmt.Fprintln(env.Stderr, "error:", err)
		}
		fmt.Fprint(env.Stderr, command.UsageString())
		return exitUsage
	default:
		fmt.Fprintln(env.Stderr, "error:", err)
		return exitError
	}
}

func newRootCommand(env Env) *cobra.Command {
	root := &cobra.Command{
		Use:   "github-funding",
		Short: "Manage FUNDING.yml and community health files of a GitHub owner",
		Long: "github-funding lists, publishes and removes the FUNDING.yml and community health files of a GitHub owner.\n\n" +
			"remove and apply only preview changes unless --yes is set.",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 {
				return usageError(fmt.Errorf("unknown command %q", args[0]))
			}
			return nil
		},
		RunE:          func(*cobra.Command, []string) error { return errUsage },
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError(err) })
	root.AddCommand(
		newValidateCommand(env),
		newListCommand(env),
		newRemoveCommand(env),
		newApplyCommand(env),
		newVersionCommand(env),
	)
	return root
}

func usageError(err error) error {
	return fmt.Errorf("%w: %w", errUsage, err)
}

// usageArgs turns a failed argument check into a usage error.
func usageArgs(check cobra.PositionalArgs) cobra.PositionalArgs {
	return func(command *cobra.Command, args []string) error {
		if err := check(command, args); err != nil {
			return usageError(err)
		}
		return nil
	}
}

// completeOwner leaves OWNER to the user: no local file is a GitHub owner.
func completeOwner(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return nil, cobra.ShellCompDirectiveNoFileComp
}

// colored turns colors off when the user passed --no-color.
func (env Env) colored(noColor bool) Env {
	env.Color = env.Color && !noColor
	return env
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
