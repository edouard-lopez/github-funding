package report_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/funding"
	"github.com/edouard-lopez/github-funding/internal/report"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

func sample() scan.Result {
	return scan.Result{
		Owner:  "me",
		Global: scan.GlobalPresent,
		Rows: []scan.Row{
			{File: funding.RepoFile{Repo: "same", Path: ".github/FUNDING.yml"}, Status: funding.Identical},
			{File: funding.RepoFile{Repo: "other", Path: "FUNDING.yml"}, Status: funding.Differs,
				Diff: funding.LineDiff{Text: " custom: [https://a]\n-github: you\n+github: me\n", Changed: 2}},
			{File: funding.RepoFile{Repo: "old", Path: ".github/FUNDING.yml"}, Status: funding.Archived},
			{File: funding.RepoFile{Repo: "copy", Path: ".github/FUNDING.yml"}, Status: funding.Fork},
		},
	}
}

func render(t *testing.T, opts report.Options) string {
	t.Helper()
	var out bytes.Buffer
	report.Render(&out, sample(), opts)
	return out.String()
}

func TestRender_plain(t *testing.T) {
	out := render(t, report.Options{})

	for _, want := range []string{
		"me/.github",
		"✔ public · FUNDING.yml present",
		"✔ identical · safe to remove",
		"⚠️ differs · 2 lines",
		"📦 archived · skipped",
		"🔀 fork · skipped (use --forks)",
		"1 ✔ identical · 1 ⚠️ differ · 1 📦 archived · 1 🔀 fork",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b[") {
		t.Errorf("plain output must not contain ANSI colors:\n%s", out)
	}
	if strings.Contains(out, "+github: me") {
		t.Errorf("diff must be hidden without ShowDiff:\n%s", out)
	}
}

func TestRender_colors(t *testing.T) {
	out := render(t, report.Options{Color: true})

	for _, want := range []string{
		"\x1b[32m" + "✔ identical",
		"\x1b[33m" + "⚠️ differs",
		"\x1b[33m" + "📦 archived",
		"\x1b[36m" + "🔀 fork",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing colored %q in:\n%q", want, out)
		}
	}
}

func TestRender_showDiff(t *testing.T) {
	out := render(t, report.Options{ShowDiff: true})

	if !strings.Contains(out, "    +github: me") {
		t.Errorf("expected indented diff in:\n%s", out)
	}
}

func TestRender_globalStates(t *testing.T) {
	cases := map[scan.GlobalState]string{
		scan.GlobalMissing:   "➕ missing · apply will create it",
		scan.GlobalNoFunding: "📝 no FUNDING.yml · apply will add it",
		scan.GlobalPrivate:   "🔒 private · GitHub ignores it, make it public",
	}
	for state, want := range cases {
		result := sample()
		result.Global = state
		var out bytes.Buffer
		report.Render(&out, result, report.Options{})
		if !strings.Contains(out.String(), want) {
			t.Errorf("%v: missing %q in:\n%s", state, want, out.String())
		}
	}
}

func TestRender_comparedForkKeepsItsMarker(t *testing.T) {
	var out bytes.Buffer
	result := scan.Result{Owner: "me", Global: scan.GlobalPresent, Rows: []scan.Row{
		{File: funding.RepoFile{Repo: "copy", Path: "FUNDING.yml", Fork: true}, Status: funding.Identical},
	}}

	report.Render(&out, result, report.Options{})

	if !strings.Contains(out.String(), "🔀 fork · ✔ identical · safe to remove") {
		t.Fatalf("expected the fork marker on a compared fork:\n%s", out.String())
	}
}

func TestRender_colorsTheDiff(t *testing.T) {
	out := render(t, report.Options{ShowDiff: true, Color: true})

	for _, want := range []string{
		"    custom: [https://a]\n",         // kept: plain
		"    \x1b[31m-github: you\x1b[0m\n", // lost by the repository: red
		"    \x1b[32m+github: me\x1b[0m\n",  // brought by the global file: green
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%q", want, out)
		}
	}
}

func TestRender_plainDiffHasNoEscapeCodes(t *testing.T) {
	out := render(t, report.Options{ShowDiff: true})

	if !strings.Contains(out, "    -github: you\n    +github: me\n") || strings.Contains(out, "\x1b[") {
		t.Errorf("expected an uncolored diff in:\n%q", out)
	}
}

func TestRender_listsRepositoriesWithTheSponsorButtonOff(t *testing.T) {
	result := sample()
	result.SponsorshipsOff = []string{"a", "b"}
	var out bytes.Buffer

	report.Render(&out, result, report.Options{})

	want := "🙈 Sponsor button off in 2 repositories: a, b\n  run: github-funding apply me --enable-sponsorships --all"
	if !strings.Contains(out.String(), want) {
		t.Errorf("missing %q in:\n%s", want, out.String())
	}
}

func TestRender_saysNothingWhenEverySponsorButtonIsOn(t *testing.T) {
	out := render(t, report.Options{})

	if strings.Contains(out, "Sponsor button") {
		t.Errorf("unexpected Sponsor button line:\n%s", out)
	}
}
