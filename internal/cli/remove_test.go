package cli_test

import (
	"strings"
	"testing"
)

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

func TestRemove_globalFlagReplacesMissingOwnerFile(t *testing.T) {
	gh := fakeGitHub{files: map[string]string{"other/FUNDING.yml": "github: you\n"}}

	code, out, errOut, _ := runChange(t, gh, "remove", "me", "--all", "--funding", writeFile(t, "github: you\n"))

	if code != 0 || !strings.Contains(out, "would open PR on me/other deleting FUNDING.yml") {
		t.Fatalf("expected a removal preview, got code=%d out=%q err=%q", code, out, errOut)
	}
}
