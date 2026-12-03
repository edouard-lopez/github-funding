// Command github-funding lists and syncs FUNDING.yml files of a GitHub owner.
package main

import (
	"os"

	"github.com/edouard-lopez/github-funding/internal/cli"
	"github.com/edouard-lopez/github-funding/internal/ghcli"
)

func main() {
	client := ghcli.New(ghcli.ExecGH)
	os.Exit(cli.Run(os.Args[1:], cli.Env{
		GitHub:   client,
		Changer:  client,
		Stdout:   os.Stdout,
		Stderr:   os.Stderr,
		Color:    isTerminal(os.Stdout) && os.Getenv("NO_COLOR") == "",
		Progress: isTerminal(os.Stderr),
	}))
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
