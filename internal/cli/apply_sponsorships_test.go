package cli_test

import (
	"strings"
	"testing"
)

func TestApply_previewsTurningSponsorButtonsOn(t *testing.T) {
	code, out, errOut, changer := runChange(t, fakeGitHub{}, "apply", "me", "--enable-sponsorships", "--all")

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

func TestApply_turnsSponsorButtonsOnOrOff(t *testing.T) {
	cases := map[string]struct {
		sponsors map[string]bool
		args     []string
		want     string
	}{
		"all on":       {nil, []string{"--enable-sponsorships", "--all"}, "sponsor on me/other"},
		"selected on":  {nil, []string{"other", "--enable-sponsorships"}, "sponsor on me/other"},
		"selected off": {map[string]bool{"other": true}, []string{"other", "--disable-sponsorships"}, "sponsor off me/other"},
		"already on":   {map[string]bool{"other": true}, []string{"--enable-sponsorships", "--all"}, ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			args := append([]string{"apply", "me", "--yes"}, tc.args...)

			code, _, errOut, changer := runChange(t, fakeGitHub{sponsors: tc.sponsors}, args...)

			if code != 0 {
				t.Fatalf("expected success, got %d: %s", code, errOut)
			}
			if got := strings.Join(changer.calls, ","); got != tc.want {
				t.Fatalf("expected %q, got %q", tc.want, got)
			}
		})
	}
}

func TestApply_publishesFilesBeforeTurningSponsorButtonsOn(t *testing.T) {
	global := writeFile(t, "github: [me, you]\n")

	code, _, errOut, changer := runChange(t, withGlobalAndOther(),
		"apply", "me", "--funding", global, "--enable-sponsorships", "--all", "--yes")

	if code != 0 {
		t.Fatalf("expected success, got %d: %s", code, errOut)
	}
	want := "pr me/.github .github/FUNDING.yml,sponsor on me/other"
	if got := strings.Join(changer.calls, ","); got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestApply_rejectsInvalidSponsorshipSelections(t *testing.T) {
	cases := map[string][]string{
		"no repository":      {"--enable-sponsorships"},
		"both flags":         {"--enable-sponsorships", "--disable-sponsorships", "--all"},
		"repository alone":   {"other"},
		"all without a flag": {"--all"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			code, _, errOut, changer := runChange(t, fakeGitHub{}, append([]string{"apply", "me", "--yes"}, args...)...)

			if code != 2 || len(changer.calls) != 0 {
				t.Fatalf("expected a usage error, got code=%d calls=%v err=%q", code, changer.calls, errOut)
			}
		})
	}
}

func TestApply_rejectsAnUnknownRepository(t *testing.T) {
	code, _, errOut, _ := runChange(t, fakeGitHub{}, "apply", "me", "nope", "--enable-sponsorships", "--yes")

	if code == 0 || !strings.Contains(errOut, "nope") {
		t.Fatalf("expected an error naming nope, got code=%d err=%q", code, errOut)
	}
}
