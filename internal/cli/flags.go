package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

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
