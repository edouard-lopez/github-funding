package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/cli"
	"github.com/edouard-lopez/github-funding/internal/plan"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

type fakeChanger struct{ calls []string }

func (f *fakeChanger) CreatePublicRepo(owner, name string) error {
	f.calls = append(f.calls, "create "+owner+"/"+name)
	return nil
}

func (f *fakeChanger) ProposeChange(owner, repo string, change plan.Change) (string, error) {
	f.calls = append(f.calls, "pr "+owner+"/"+repo+" "+change.Path)
	return "https://github.com/" + owner + "/" + repo + "/pull/1", nil
}

func runChange(t *testing.T, gh scan.GitHub, args ...string) (int, string, string, *fakeChanger) {
	t.Helper()
	changer := &fakeChanger{}
	var stdout, stderr bytes.Buffer
	code := cli.Run(args, cli.Env{GitHub: gh, Changer: changer, Stdout: &stdout, Stderr: &stderr})
	return code, stdout.String(), stderr.String(), changer
}

func withGlobalAndOther() fakeGitHub {
	return fakeGitHub{files: map[string]string{
		".github/.github/FUNDING.yml": "github: me\n",
		"other/FUNDING.yml":           "github: you\n",
	}}
}

func TestChanges_highlightRepositoriesWhenColored(t *testing.T) {
	global := writeFile(t, "github: [me, you]\n")
	cases := map[string]struct {
		args []string
		want string
	}{
		"remove in red":  {[]string{"remove", "me", "other"}, "on \x1b[31mme/other\x1b[0m deleting"},
		"apply in green": {[]string{"apply", "me", "--funding", global}, "on \x1b[32mme/.github\x1b[0m writing"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			env := cli.Env{GitHub: withGlobalAndOther(), Changer: &fakeChanger{}, Stdout: &stdout, Stderr: &stderr, Color: true}

			cli.Run(tc.args, env)

			if !strings.Contains(stdout.String(), tc.want) {
				t.Fatalf("missing %q in:\n%q", tc.want, stdout.String())
			}
		})
	}
}

func TestGlobalFlag_isADeprecatedAliasOfFunding(t *testing.T) {
	for _, args := range [][]string{
		{"list", "me", "--global", writeFile(t, "github: you\n")},
		{"remove", "me", "--all", "--global", writeFile(t, "github: you\n")},
		{"apply", "me", "--global", writeFile(t, "github: [me, you]\n")},
	} {
		t.Run(args[0], func(t *testing.T) {
			code, out, errOut, _ := runChange(t, withGlobalAndOther(), args...)

			if code != 0 || !strings.Contains(out, "other") && args[0] != "apply" {
				t.Fatalf("expected --global to work, got code=%d out=%q err=%q", code, out, errOut)
			}
			if !strings.Contains(errOut, "--global is deprecated, use --funding") {
				t.Fatalf("expected a deprecation warning, got %q", errOut)
			}
		})
	}
}

func TestGlobalFlag_isHiddenFromHelp(t *testing.T) {
	for _, command := range []string{"list", "remove", "apply"} {
		_, out, _, _ := runChange(t, nil, command, "-h")
		if strings.Contains(out, "-global") || !strings.Contains(out, "-funding") {
			t.Errorf("%s -h must show --funding only:\n%s", command, out)
		}
	}
}
