package cli_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/scan"
)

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

func TestList_withoutAnyGlobalFileSuggestsFundingFlag(t *testing.T) {
	code, _, errOut := run(t, fakeGitHub{}, "list", "me")
	if code != 1 || !strings.Contains(errOut, "pass one with --funding") {
		t.Fatalf("expected a hint at --funding, got code=%d err=%q", code, errOut)
	}
}
