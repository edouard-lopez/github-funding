package cli_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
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
		"apply in green": {[]string{"apply", "me", "--global", global}, "on \x1b[32mme/.github\x1b[0m writing"},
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

func TestChanges_noColorFlagDisablesColors(t *testing.T) {
	global := writeFile(t, "github: [me, you]\n")
	for name, args := range map[string][]string{
		"remove": {"remove", "me", "other", "--no-color"},
		"apply":  {"apply", "me", "--global", global, "--no-color"},
	} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			env := cli.Env{GitHub: withGlobalAndOther(), Changer: &fakeChanger{}, Stdout: &stdout, Stderr: &stderr, Color: true}

			code := cli.Run(args, env)

			if code != 0 || strings.Contains(stdout.String(), "\x1b[") {
				t.Fatalf("expected plain output, got code=%d out=%q err=%q", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestScanCommands_acceptAGlobalURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("github: you\n"))
	}))
	defer server.Close()
	for name, args := range map[string][]string{
		"list":   {"list", "me", "--global", server.URL + "/FUNDING.yml"},
		"remove": {"remove", "me", "--all", "--global", server.URL + "/FUNDING.yml"},
	} {
		t.Run(name, func(t *testing.T) {
			code, out, errOut, _ := runChange(t, fakeGitHub{files: map[string]string{"other/FUNDING.yml": "github: you\n"}}, args...)

			if code != 0 || !strings.Contains(out, "other") {
				t.Fatalf("expected the URL as reference, got code=%d out=%q err=%q", code, out, errOut)
			}
		})
	}
}
