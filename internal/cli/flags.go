package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

// addYesFlag defines --yes, which remove and apply need to change GitHub.
func addYesFlag(flags *flag.FlagSet) *bool {
	return flags.Bool("yes", false, "apply the changes instead of previewing them")
}

// addNoColorFlag defines --no-color for every command that colors its output.
func addNoColorFlag(flags *flag.FlagSet) *bool {
	return flags.Bool("no-color", false, "disable colors (also off when piped or with NO_COLOR set)")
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
