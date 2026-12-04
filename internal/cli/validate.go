package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/edouard-lopez/github-funding/internal/funding"
)

func newValidateCommand(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "validate FILE|URL",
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

// readOptionalFunding returns nil when no file or URL is given.
func readOptionalFunding(from string) ([]byte, error) {
	if from == "" {
		return nil, nil
	}
	return readValidFunding(from)
}

// readValidFunding reads a FUNDING.yml from a file or URL, and validates it.
func readValidFunding(from string) ([]byte, error) {
	content, err := readSource(from)
	if err != nil {
		return nil, err
	}
	if err := validateFunding(from, content); err != nil {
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
