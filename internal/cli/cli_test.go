package cli_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/cli"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

type fakeGitHub struct{ files map[string]string }

func (fakeGitHub) ListRepos(string) ([]scan.Repo, error) {
	return []scan.Repo{{Name: ".github"}, {Name: "other"}}, nil
}

func (fakeGitHub) GetRepo(_, name string) (scan.Repo, bool, error) {
	return scan.Repo{Name: name}, true, nil
}

func (f fakeGitHub) GetFile(_, repo, path string) ([]byte, bool, error) {
	content, ok := f.files[repo+"/"+path]
	return []byte(content), ok, nil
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

func TestValidate_validFile(t *testing.T) {
	code, out, _ := run(t, nil, "validate", writeFile(t, "github: me\n"))
	if code != 0 || !strings.Contains(out, "✔ valid") {
		t.Fatalf("expected success, got code=%d out=%q", code, out)
	}
}

func TestValidate_invalidFileListsErrors(t *testing.T) {
	code, _, errOut := run(t, nil, "validate", writeFile(t, "gihub: me\n"))
	if code != 1 || !strings.Contains(errOut, `unknown key "gihub"`) {
		t.Fatalf("expected failure, got code=%d err=%q", code, errOut)
	}
}

func TestList_flagsAfterOwner(t *testing.T) {
	gh := fakeGitHub{files: map[string]string{
		".github/.github/FUNDING.yml": "github: me\n",
		"other/FUNDING.yml":           "github: you\n",
	}}

	code, out, errOut := run(t, gh, "list", "me", "--diff", "--no-color")

	if code != 0 {
		t.Fatalf("expected success, got %d: %s", code, errOut)
	}
	for _, want := range []string{"⚠️ differs · 2 lines", "    -github: you", "    +github: me"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestList_globalFlagOverridesOwnerFile(t *testing.T) {
	gh := fakeGitHub{files: map[string]string{"other/FUNDING.yml": "github: you\n"}}

	code, out, errOut := run(t, gh, "list", "me", "--funding", writeFile(t, "github: you\n"), "--no-color")

	if code != 0 || !strings.Contains(out, "✔ identical") {
		t.Fatalf("expected identical, got code=%d out=%s err=%s", code, out, errOut)
	}
}

func TestList_rejectsInvalidGlobal(t *testing.T) {
	code, _, errOut := run(t, fakeGitHub{}, "list", "me", "--funding", writeFile(t, "gihub: me\n"))
	if code != 1 || !strings.Contains(errOut, "unknown key") {
		t.Fatalf("expected invalid global error, got code=%d err=%q", code, errOut)
	}
}

func TestList_withoutOwnerShowsUsage(t *testing.T) {
	code, _, errOut := run(t, fakeGitHub{}, "list")
	if code != 2 || !strings.Contains(errOut, "Usage:") {
		t.Fatalf("expected usage, got code=%d err=%q", code, errOut)
	}
}

func TestUnknownCommandShowsUsage(t *testing.T) {
	code, _, errOut := run(t, nil, "frobnicate")
	if code != 2 || !strings.Contains(errOut, "Usage:") {
		t.Fatalf("expected usage, got code=%d err=%q", code, errOut)
	}
}

type failingGitHub struct{ fakeGitHub }

func (failingGitHub) ListRepos(string) ([]scan.Repo, error) {
	return nil, errors.New("boom")
}

func TestList_reportsGitHubErrors(t *testing.T) {
	gh := failingGitHub{fakeGitHub{files: map[string]string{".github/.github/FUNDING.yml": "github: me\n"}}}
	code, _, errOut := run(t, gh, "list", "me")
	if code != 1 || !strings.Contains(errOut, "boom") {
		t.Fatalf("expected error, got code=%d err=%q", code, errOut)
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
		"validate": {"Validate a FUNDING.yml file", "Usage:\n  github-funding validate FILE"},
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

func TestCompletion_printsAScriptPerShell(t *testing.T) {
	for shell, want := range map[string]string{
		"bash": "__start_github-funding",
		"zsh":  "#compdef github-funding",
		"fish": "complete -c github-funding",
	} {
		code, out, errOut := run(t, nil, "completion", shell)
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("completion %s: expected %q, got code=%d err=%q", shell, want, code, errOut)
		}
	}
}

func TestCompletion_suggestsCommandsAndFlags(t *testing.T) {
	cases := map[string]struct {
		args  []string
		wants []string
	}{
		"commands":    {[]string{"__complete", ""}, []string{"validate", "list", "remove", "apply", "version", "completion"}},
		"apply flags": {[]string{"__complete", "apply", "me", "--"}, []string{"--funding", "--security", "--issue-template", "--yes"}},
		"list flags":  {[]string{"__complete", "list", "me", "--"}, []string{"--funding", "--diff", "--forks", "--no-color"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, out, _ := run(t, nil, tc.args...)
			if strings.Contains(out, "`") {
				t.Errorf("descriptions must not show help's backquotes:\n%s", out)
			}
			for _, want := range tc.wants {
				if !strings.Contains(out, want+"\t") && !strings.Contains(out, want+"\n") {
					t.Errorf("missing %q in:\n%s", want, out)
				}
			}
		})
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
