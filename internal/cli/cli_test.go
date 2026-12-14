package cli_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/cli"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

type fakeGitHub struct {
	files    map[string]string
	sponsors map[string]bool // repositories with the Sponsor button on
}

func (f fakeGitHub) Sponsorships(_ string, repos []string) (map[string]bool, error) {
	enabled := map[string]bool{}
	for _, repo := range repos {
		enabled[repo] = f.sponsors[repo]
	}
	return enabled, nil
}

func (fakeGitHub) ListRepos(string) ([]scan.Repo, error) {
	return []scan.Repo{{Name: ".github"}, {Name: "other"}}, nil
}

func (fakeGitHub) GetRepo(_, name string) (scan.Repo, bool, error) {
	return scan.Repo{Name: name}, true, nil
}

func (f fakeGitHub) FindFiles(_ string, repos, paths []string) ([]scan.File, error) {
	var found []scan.File
	for _, repo := range repos {
		for _, path := range paths {
			if content, ok := f.files[repo+"/"+path]; ok {
				found = append(found, scan.File{Repo: repo, Path: path, Content: []byte(content)})
			}
		}
	}
	return found, nil
}

func run(t *testing.T, gh scan.GitHub, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := cli.Run(args, cli.Env{GitHub: gh, Stdout: &stdout, Stderr: &stderr})
	return code, stdout.String(), stderr.String()
}

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "FUNDING.yml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestUnknownCommandShowsUsage(t *testing.T) {
	code, _, errOut := run(t, nil, "frobnicate")
	if code != 2 || !strings.Contains(errOut, "Usage:") {
		t.Fatalf("expected usage, got code=%d err=%q", code, errOut)
	}
}

func TestHelpGoesToStdoutAndSucceeds(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"-h"}, {"--help"}, {"list", "-h"}, {"apply", "--help"}} {
		code, out, errOut := run(t, nil, args...)
		if code != 0 || !strings.Contains(out, "Usage:") || errOut != "" {
			t.Errorf("%v: expected usage on stdout with code 0, got code=%d out=%q err=%q", args, code, out, errOut)
		}
	}
}

func TestUsageErrorSaysWhatIsWrong(t *testing.T) {
	code, _, errOut := run(t, fakeGitHub{}, "list", "me", "--bogus")
	if code != 2 || !strings.Contains(errOut, "-bogus") || !strings.Contains(errOut, "Usage:") {
		t.Fatalf("expected the bad flag and usage, got code=%d err=%q", code, errOut)
	}
}

func TestVersion(t *testing.T) {
	code, out, _ := run(t, nil, "version")
	if code != 0 || !strings.HasPrefix(out, "github-funding ") {
		t.Fatalf("expected a version line, got code=%d out=%q", code, out)
	}
}

func TestCommandHelpDocumentsItsFlags(t *testing.T) {
	cases := map[string][]string{
		"validate": {"Validate a FUNDING.yml file", "Usage:\n  github-funding validate FILE|URL"},
		"list":     {"List an owner's FUNDING.yml files", "Usage:\n  github-funding list OWNER", "Flags:", "-diff", "print a diff under each differing file", "-no-color"},
		"remove":   {"Open pull requests to remove selected repositories", "Usage:\n  github-funding remove OWNER", "Flags:", "-all", "-yes", "allow removing from forks"},
		"apply":    {"Publish default community health files", "Usage:\n  github-funding apply OWNER", "Flags:", "-funding", "-yes"},
	}
	for command, wants := range cases {
		code, out, _ := run(t, nil, command, "-h")
		for _, want := range wants {
			if code != 0 || !strings.Contains(out, want) {
				t.Errorf("%s -h: missing %q (code=%d) in:\n%s", command, want, code, out)
			}
		}
	}
}

func TestUsagePointsToCommandHelp(t *testing.T) {
	_, out, _ := run(t, nil, "help")
	for _, want := range []string{
		"only preview changes unless --yes is set",
		"Validate a FUNDING.yml file",
		"List an owner's FUNDING.yml files",
		"Open pull requests to remove selected repositories",
		"Publish default community health files",
		"Print the github-funding version",
		"Generate the autocompletion script",
		"github-funding [command] --help",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected help to contain %q:\n%s", want, out)
		}
	}
}

// slowCommands are the commands that call GitHub, with the spinner each one shows.
func slowCommands(t *testing.T) map[string]struct {
	args    []string
	spinner string
} {
	global := writeFile(t, "github: [me, you]\n")
	return map[string]struct {
		args    []string
		spinner string
	}{
		"list":   {[]string{"list", "me"}, "⠋ Scanning me"},
		"remove": {[]string{"remove", "me", "--all"}, "⠋ Scanning me"},
		"apply":  {[]string{"apply", "me", "--funding", global}, "⠋ Reading me/.github"},
	}
}

func TestSlowCommands_reportTimeSpentOnStderr(t *testing.T) {
	for name, tc := range slowCommands(t) {
		t.Run(name, func(t *testing.T) {
			code, out, errOut, _ := runChange(t, withGlobalAndOther(), tc.args...)

			if code != 0 || !strings.Contains(errOut, "⏱ "+name+" took ") || strings.Contains(out, "⏱") {
				t.Fatalf("expected the time spent on stderr only, got code=%d out=%q err=%q", code, out, errOut)
			}
		})
	}
}

func TestSlowCommands_spinOnlyWithProgress(t *testing.T) {
	for name, tc := range slowCommands(t) {
		for _, progress := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s progress=%v", name, progress), func(t *testing.T) {
				var stdout, stderr bytes.Buffer
				env := cli.Env{GitHub: withGlobalAndOther(), Changer: &fakeChanger{}, Stdout: &stdout, Stderr: &stderr, Progress: progress}

				cli.Run(tc.args, env)

				if got := strings.Contains(stderr.String(), tc.spinner); got != progress {
					t.Errorf("expected spinner %q=%v in stderr %q", tc.spinner, progress, stderr.String())
				}
				if strings.Contains(stdout.String(), "⠋") {
					t.Errorf("the spinner must never reach stdout: %q", stdout.String())
				}
			})
		}
	}
}
