package cli_test

import (
	"strings"
	"testing"
)

func TestSponsorships_previewsByDefault(t *testing.T) {
	code, out, errOut, changer := runChange(t, fakeGitHub{}, "sponsorships", "me")

	if code != 0 {
		t.Fatalf("expected success, got %d: %s", code, errOut)
	}
	if len(changer.calls) != 0 {
		t.Fatalf("a preview must not change GitHub: %v", changer.calls)
	}
	if !strings.Contains(out, "[dry-run] would turn on the Sponsor button of me/other") {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestSponsorships_yesTurnsButtonsOn(t *testing.T) {
	code, _, errOut, changer := runChange(t, fakeGitHub{}, "sponsorships", "me", "--yes")

	if code != 0 {
		t.Fatalf("expected success, got %d: %s", code, errOut)
	}
	if got := strings.Join(changer.calls, ","); got != "sponsor me/other" {
		t.Fatalf("unexpected calls %s", got)
	}
}

func TestSponsorships_nothingToDoWhenAlreadyOn(t *testing.T) {
	gh := fakeGitHub{sponsors: map[string]bool{"other": true}}

	code, out, _, changer := runChange(t, gh, "sponsorships", "me", "--yes")

	if code != 0 || len(changer.calls) != 0 || !strings.Contains(out, "nothing to do") {
		t.Fatalf("expected nothing to do, got code=%d calls=%v out=%q", code, changer.calls, out)
	}
}

func TestSponsorships_requiresAnOwner(t *testing.T) {
	code, _, errOut, _ := runChange(t, fakeGitHub{}, "sponsorships")
	if code != 2 || !strings.Contains(errOut, "Usage:") {
		t.Fatalf("expected usage, got code=%d err=%q", code, errOut)
	}
}
