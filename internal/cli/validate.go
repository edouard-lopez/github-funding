package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/edouard-lopez/github-funding/internal/funding"
)

func newValidateCommand(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "validate FILE",
		Short: "Validate a FUNDING.yml file against GitHub's documented format",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: func(_ *cobra.Command, args []string) error {
			if _, err := readValidFunding(args[0]); err != nil {
				return err
			}
			fmt.Fprintf(env.Stdout, "✔ valid: %s\n", args[0])
			return nil
		},
	}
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
