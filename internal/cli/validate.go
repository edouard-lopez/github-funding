package cli

import (
	"errors"
	"fmt"
	"os"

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
