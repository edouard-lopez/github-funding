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

func TestApply_requiresGlobal(t *testing.T) {
	code, _, errOut, _ := runChange(t, withGlobalAndOther(), "apply", "me")
	if code != 2 || !strings.Contains(errOut, "usage") {
		t.Fatalf("expected usage, got code=%d err=%q", code, errOut)
	}
}

func TestApply_proposesUpdatedGlobal(t *testing.T) {
	global := writeFile(t, "github: [me, you]\n")

	code, _, errOut, changer := runChange(t, withGlobalAndOther(), "apply", "me", "--global", global, "--yes")

	if code != 0 {
		t.Fatalf("expected success, got %d: %s", code, errOut)
	}
	if got := strings.Join(changer.calls, ","); got != "pr me/.github .github/FUNDING.yml" {
		t.Fatalf("unexpected calls %s", got)
	}
}

func TestApply_inSyncDoesNothing(t *testing.T) {
	global := writeFile(t, "github: me\n")

	code, out, _, changer := runChange(t, withGlobalAndOther(), "apply", "me", "--global", global, "--yes")

	if code != 0 || len(changer.calls) != 0 || !strings.Contains(out, "nothing to do") {
		t.Fatalf("expected no change, got code=%d calls=%v out=%q", code, changer.calls, out)
	}
}

func TestRemove_globalFlagReplacesMissingOwnerFile(t *testing.T) {
	gh := fakeGitHub{files: map[string]string{"other/FUNDING.yml": "github: you\n"}}

	code, out, errOut, _ := runChange(t, gh, "remove", "me", "--all", "--global", writeFile(t, "github: you\n"))

	if code != 0 || !strings.Contains(out, "would open PR on me/other deleting FUNDING.yml") {
		t.Fatalf("expected a removal preview, got code=%d out=%q err=%q", code, out, errOut)
	}
}
