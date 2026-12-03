package plan_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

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
			actions, err := plan.Apply("me", tc.state, tc.current, desired)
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

func TestPreview_describesActionsWithoutChangingGitHub(t *testing.T) {
	actions, _ := plan.Apply("me", scan.GlobalMissing, nil, []byte("github: me\n"))
	var out bytes.Buffer

	plan.Preview(actions, &out)

	for _, want := range []string{"[dry-run]", "create public repository me/.github", "open PR on me/.github"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%s", want, out.String())
		}
	}
}

func TestRun_appliesActionsInOrder(t *testing.T) {
	changer := &fakeChanger{}
	actions, _ := plan.Apply("me", scan.GlobalMissing, nil, []byte("github: me\n"))
	var out bytes.Buffer

	if err := plan.Run(changer, actions, &out); err != nil {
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

	plan.Preview(nil, &preview)
	if err := plan.Run(&fakeChanger{}, nil, &run); err != nil {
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
