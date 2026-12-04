package cli

import (
	"flag"
	"fmt"
	"strings"
)

// synopses lists each command's arguments and description in usage order.
var synopses = []struct {
	command     string
	args        string
	description string
}{
	{"validate", "FILE|URL", "Validate a FUNDING.yml file against GitHub's documented format."},
	{"list", "OWNER [--global FILE|URL] [--diff] [--forks] [--no-color]", "List an owner's FUNDING.yml files and compare them with the global file."},
	{"remove", "OWNER (REPO... | --all) [--global FILE|URL] [--forks] [--no-color] [--yes]", "Open pull requests to remove selected repositories' redundant FUNDING.yml files."},
	{"apply", "OWNER --FLAG FILE|URL... [--no-color] [--yes]", "Publish default community health files, such as FUNDING.yml, to OWNER/.github."},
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
	if hasFlags(flags) {
		text.WriteString("\nFlags:\n")
		flags.SetOutput(&text)
		flags.PrintDefaults()
	}
	return text.String()
}

func hasFlags(flags *flag.FlagSet) bool {
	found := false
	flags.VisitAll(func(*flag.Flag) { found = true })
	return found
}
