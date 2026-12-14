package plan_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/ansi"
	"github.com/edouard-lopez/github-funding/internal/funding"
	"github.com/edouard-lopez/github-funding/internal/plan"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

func scanned() scan.Result {
	row := func(repo, path string, status funding.Status) scan.Row {
		return scan.Row{File: funding.RepoFile{Repo: repo, Path: path}, Status: status}
	}
	return scan.Result{Owner: "me", Rows: []scan.Row{
		row("same", ".github/FUNDING.yml", funding.Identical),
		row("other", "FUNDING.yml", funding.Differs),
		row("old", ".github/FUNDING.yml", funding.Archived),
		row("copy", ".github/FUNDING.yml", funding.Fork),
	}}
}

func targets(actions []plan.Action) []string {
	var out []string
	for _, action := range actions {
		out = append(out, action.Repo+"/"+action.Change.Path)
	}
	return out
}

func TestRemovals_allSkipsArchivedAndForks(t *testing.T) {
	actions, err := plan.Removals(scanned(), plan.Selection{All: true})
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(targets(actions), ",")
	if got != "same/.github/FUNDING.yml,other/FUNDING.yml" {
		t.Fatalf("unexpected targets %s", got)
	}
	if actions[0].Change.Content != nil {
		t.Fatal("a removal must have nil content")
	}
}

func TestRemovals_selectedRepos(t *testing.T) {
	actions, err := plan.Removals(scanned(), plan.Selection{Repos: []string{"other"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(targets(actions), ","); got != "other/FUNDING.yml" {
		t.Fatalf("unexpected targets %s", got)
	}
}

func TestRemovals_refusesSkippedOrUnknownRepos(t *testing.T) {
	for _, repo := range []string{"old", "copy", "ghost"} {
		if _, err := plan.Removals(scanned(), plan.Selection{Repos: []string{repo}}); err == nil {
			t.Errorf("%s: expected an error", repo)
		}
	}
}

func TestRemovals_requiresASelection(t *testing.T) {
	if _, err := plan.Removals(scanned(), plan.Selection{}); !errors.Is(err, plan.ErrNothingSelected) {
		t.Fatalf("expected ErrNothingSelected, got %v", err)
	}
}

// globalFunding is the FUNDING.yml to publish, over the current one ("" when absent).
func globalFunding(content, current string) plan.File {
	file := plan.File{Path: scan.GlobalPath, Content: []byte(content)}
	if current != "" {
		file.Current = []byte(current)
	}
	return file
}

func TestApply(t *testing.T) {
	desired := []byte("github: me\n")
	cases := map[string]struct {
		state   scan.GlobalState
		current []byte
		want    []plan.Kind
		wantErr bool
	}{
		"missing repo":     {scan.GlobalMissing, nil, []plan.Kind{plan.CreateRepo, plan.ProposeChange}, false},
		"no funding yet":   {scan.GlobalNoFunding, nil, []plan.Kind{plan.ProposeChange}, false},
		"outdated funding": {scan.GlobalPresent, []byte("github: old\n"), []plan.Kind{plan.ProposeChange}, false},
		"already in sync":  {scan.GlobalPresent, desired, nil, false},
		"private repo":     {scan.GlobalPrivate, nil, nil, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			actions, err := plan.Apply("me", tc.state, []plan.File{{Path: scan.GlobalPath, Content: desired, Current: tc.current}})
			if (err != nil) != tc.wantErr {
				t.Fatalf("unexpected error %v", err)
			}
			var kinds []plan.Kind
			for _, action := range actions {
				kinds = append(kinds, action.Kind)
			}
			if len(kinds) != len(tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, kinds)
			}
			for i := range kinds {
				if kinds[i] != tc.want[i] {
					t.Fatalf("expected %v, got %v", tc.want, kinds)
				}
			}
		})
	}
}

type fakeChanger struct{ calls []string }

func (f *fakeChanger) CreatePublicRepo(owner, name string) error {
	f.calls = append(f.calls, "create "+owner+"/"+name)
	return nil
}

func (f *fakeChanger) ProposeChange(owner, repo string, change plan.Change) (string, error) {
	f.calls = append(f.calls, "pr "+owner+"/"+repo+" "+change.Path)
	return "https://github.com/" + owner + "/" + repo + "/pull/1", nil
}

func (f *fakeChanger) SetSponsorships(owner, repo string, enabled bool) error {
	state := map[bool]string{true: "on", false: "off"}[enabled]
	f.calls = append(f.calls, "sponsor "+state+" "+owner+"/"+repo)
	return nil
}

func TestPreview_describesActionsWithoutChangingGitHub(t *testing.T) {
	actions, _ := plan.Apply("me", scan.GlobalMissing, []plan.File{globalFunding("github: me\n", "")})
	var out bytes.Buffer

	plan.Preview(actions, plan.Output{Writer: &out})

	for _, want := range []string{"[dry-run]", "create public repository me/.github", "open PR on me/.github"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%s", want, out.String())
		}
	}
}

func TestRun_appliesActionsInOrder(t *testing.T) {
	changer := &fakeChanger{}
	actions, _ := plan.Apply("me", scan.GlobalMissing, []plan.File{globalFunding("github: me\n", "")})
	var out bytes.Buffer

	if err := plan.Run(changer, actions, plan.Output{Writer: &out}); err != nil {
		t.Fatal(err)
	}

	want := "create me/.github,pr me/.github .github/FUNDING.yml"
	if got := strings.Join(changer.calls, ","); got != want {
		t.Fatalf("expected %s, got %s", want, got)
	}
	if !strings.Contains(out.String(), "https://github.com/me/.github/pull/1") {
		t.Errorf("expected PR URL in:\n%s", out.String())
	}
}

func TestPreviewAndRun_reportNothingToDo(t *testing.T) {
	var preview, run bytes.Buffer

	plan.Preview(nil, plan.Output{Writer: &preview})
	if err := plan.Run(&fakeChanger{}, nil, plan.Output{Writer: &run}); err != nil {
		t.Fatal(err)
	}

	for _, out := range []string{preview.String(), run.String()} {
		if out != "✔ nothing to do\n" {
			t.Errorf("expected nothing to do, got %q", out)
		}
	}
}

func TestKind_values(t *testing.T) {
	cases := []struct {
		got  plan.Kind
		want plan.Kind
	}{
		{plan.CreateRepo, "create repository"},
		{plan.ProposeChange, "propose change"},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("expected %q, got %q", tc.want, tc.got)
		}
	}
}

func colored(out *bytes.Buffer) plan.Output {
	return plan.Output{Writer: out, Painter: ansi.Painter{Enabled: true}}
}

func TestPreview_highlightsRemovalsInRedAndAdditionsInGreen(t *testing.T) {
	removals, _ := plan.Removals(scanned(), plan.Selection{Repos: []string{"other"}})
	additions, _ := plan.Apply("me", scan.GlobalMissing, []plan.File{globalFunding("github: me\n", "")})
	var out bytes.Buffer

	plan.Preview(removals, colored(&out))
	plan.Preview(additions, colored(&out))

	for _, want := range []string{
		"would open PR on \x1b[31mme/other\x1b[0m deleting FUNDING.yml",
		"would create public repository \x1b[32mme/.github\x1b[0m",
		"would open PR on \x1b[32mme/.github\x1b[0m writing .github/FUNDING.yml",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%q", want, out.String())
		}
	}
}

func TestRun_highlightsTargets(t *testing.T) {
	actions, _ := plan.Apply("me", scan.GlobalMissing, []plan.File{globalFunding("github: me\n", "")})
	var out bytes.Buffer

	if err := plan.Run(&fakeChanger{}, actions, colored(&out)); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"✔ created \x1b[32mme/.github\x1b[0m",
		"✔ opened PR on \x1b[32mme/.github\x1b[0m: https://github.com/me/.github/pull/1",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%q", want, out.String())
		}
	}
}

type failingChanger struct{ fakeChanger }

func (failingChanger) ProposeChange(string, string, plan.Change) (string, error) {
	return "", errors.New("boom")
}

func TestRun_errorsStayPlain(t *testing.T) {
	removals, _ := plan.Removals(scanned(), plan.Selection{Repos: []string{"other"}})
	var out bytes.Buffer

	err := plan.Run(&failingChanger{}, removals, colored(&out))

	if err == nil || strings.Contains(err.Error(), "\x1b[") || !strings.Contains(err.Error(), "me/other") {
		t.Fatalf("expected a plain error naming me/other, got %q", err)
	}
}

func TestApply_publishesEveryFileThatChanges(t *testing.T) {
	files := []plan.File{
		globalFunding("github: [me]\n", "github: me # same platforms\n"),
		{Path: ".github/CODE_OF_CONDUCT.md", Content: []byte("be kind\n"), Current: []byte("be kind\n")},
		{Path: ".github/SECURITY.md", Content: []byte("mail me\n"), Current: []byte("old\n")},
		{Path: ".github/ISSUE_TEMPLATE/bug.yml", Content: []byte("name: Bug\n")},
	}

	actions, err := plan.Apply("me", scan.GlobalPresent, files)

	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(targets(actions), ","); got != ".github/.github/SECURITY.md,.github/.github/ISSUE_TEMPLATE/bug.yml" {
		t.Fatalf("expected only the changed files, got %s", got)
	}
	for _, action := range actions { // the files share one pull request, and its title
		if title := action.Change.Title; title != "chore: set the default SECURITY.md, bug.yml" {
			t.Errorf("unexpected title %q", title)
		}
	}
}
