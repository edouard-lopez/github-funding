package cli

import (
	"errors"
	"fmt"

	"github.com/edouard-lopez/github-funding/internal/funding"
)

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
