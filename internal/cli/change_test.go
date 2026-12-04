package cli_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/cli"
	"github.com/edouard-lopez/github-funding/internal/health"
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

func TestRemove_isDryRunByDefault(t *testing.T) {
	code, out, errOut, changer := runChange(t, withGlobalAndOther(), "remove", "me", "--all")

	if code != 0 {
		t.Fatalf("expected success, got %d: %s", code, errOut)
	}
	if len(changer.calls) != 0 {
		t.Fatalf("dry run must not change GitHub: %v", changer.calls)
	}
	if !strings.Contains(out, "[dry-run] would open PR on me/other deleting FUNDING.yml") {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestRemove_yesOpensPRs(t *testing.T) {
	code, _, errOut, changer := runChange(t, withGlobalAndOther(), "remove", "me", "other", "--yes")

	if code != 0 {
		t.Fatalf("expected success, got %d: %s", code, errOut)
	}
	if got := strings.Join(changer.calls, ","); got != "pr me/other FUNDING.yml" {
		t.Fatalf("unexpected calls %s", got)
	}
}

func TestRemove_withoutSelectionFails(t *testing.T) {
	code, _, errOut, _ := runChange(t, withGlobalAndOther(), "remove", "me")
	if code != 1 || !strings.Contains(errOut, "--all") {
		t.Fatalf("expected selection error, got code=%d err=%q", code, errOut)
	}
}

func TestApply_requiresAFile(t *testing.T) {
	code, _, errOut, _ := runChange(t, withGlobalAndOther(), "apply", "me")
	if code != 2 || !strings.Contains(errOut, "usage") {
		t.Fatalf("expected usage, got code=%d err=%q", code, errOut)
	}
}

func TestApply_proposesUpdatedGlobal(t *testing.T) {
	global := writeFile(t, "github: [me, you]\n")

	code, _, errOut, changer := runChange(t, withGlobalAndOther(), "apply", "me", "--funding", global, "--yes")

	if code != 0 {
		t.Fatalf("expected success, got %d: %s", code, errOut)
	}
	if got := strings.Join(changer.calls, ","); got != "pr me/.github .github/FUNDING.yml" {
		t.Fatalf("unexpected calls %s", got)
	}
}

func writeNamedFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestApply_publishesHealthFilesFromFilesAndURLs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("name: Bug\n"))
	}))
	defer server.Close()

	code, _, errOut, changer := runChange(t, withGlobalAndOther(), "apply", "me",
		"--security", writeNamedFile(t, "SECURITY.md", "# Security\n"),
		"--issue-template", server.URL+"/templates/bug.yml",
		"--issue-template", writeNamedFile(t, "config.yml", "blank_issues_enabled: false\n"),
		"--yes")

	if code != 0 {
		t.Fatalf("expected success, got %d: %s", code, errOut)
	}
	want := "pr me/.github .github/SECURITY.md," +
		"pr me/.github .github/ISSUE_TEMPLATE/bug.yml," +
		"pr me/.github .github/ISSUE_TEMPLATE/config.yml"
	if got := strings.Join(changer.calls, ","); got != want {
		t.Fatalf("calls\n got %s\nwant %s", got, want)
	}
}

func TestApply_reportsAnUnreachableURL(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	code, _, errOut, _ := runChange(t, withGlobalAndOther(), "apply", "me", "--support", server.URL+"/SUPPORT.md")

	if code != 1 || !strings.Contains(errOut, "404") {
		t.Fatalf("expected a 404 error, got code=%d err=%q", code, errOut)
	}
}

func TestApply_validatesAGlobalURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("gihub: me\n"))
	}))
	defer server.Close()

	code, _, errOut, _ := runChange(t, withGlobalAndOther(), "apply", "me", "--funding", server.URL+"/FUNDING.yml")

	if code != 1 || !strings.Contains(errOut, `unknown key "gihub"`) {
		t.Fatalf("expected a validation error, got code=%d err=%q", code, errOut)
	}
}

func TestApply_helpListsAFlagPerHealthFile(t *testing.T) {
	_, out, errOut, _ := runChange(t, nil, "apply", "-h")

	for _, kind := range health.Kinds {
		if !strings.Contains(out+errOut, "-"+kind.Flag+" ") {
			t.Errorf("help misses --%s:\n%s", kind.Flag, out+errOut)
		}
	}
}

func TestApply_inSyncDoesNothing(t *testing.T) {
	global := writeFile(t, "github: me\n")

	code, out, _, changer := runChange(t, withGlobalAndOther(), "apply", "me", "--funding", global, "--yes")

	if code != 0 || len(changer.calls) != 0 || !strings.Contains(out, "nothing to do") {
		t.Fatalf("expected no change, got code=%d calls=%v out=%q", code, changer.calls, out)
	}
}

func TestRemove_globalFlagReplacesMissingOwnerFile(t *testing.T) {
	gh := fakeGitHub{files: map[string]string{"other/FUNDING.yml": "github: you\n"}}

	code, out, errOut, _ := runChange(t, gh, "remove", "me", "--all", "--funding", writeFile(t, "github: you\n"))

	if code != 0 || !strings.Contains(out, "would open PR on me/other deleting FUNDING.yml") {
		t.Fatalf("expected a removal preview, got code=%d out=%q err=%q", code, out, errOut)
	}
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
