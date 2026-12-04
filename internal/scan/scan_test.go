package scan_test

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/edouard-lopez/github-funding/internal/funding"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

const global = "github: me\n"

type fakeGitHub struct {
	repos []scan.Repo
	files map[string]string // key: "repo/path"
}

func (f fakeGitHub) ListRepos(string) ([]scan.Repo, error) { return f.repos, nil }

func (f fakeGitHub) GetRepo(_, name string) (scan.Repo, bool, error) {
	for _, repo := range f.repos {
		if repo.Name == name {
			return repo, true, nil
		}
	}
	return scan.Repo{}, false, nil
}

func (f fakeGitHub) GetFile(_, repo, path string) ([]byte, bool, error) {
	content, ok := f.files[repo+"/"+path]
	return []byte(content), ok, nil
}

func TestScan_classifiesEveryFundingFile(t *testing.T) {
	gh := fakeGitHub{
		repos: []scan.Repo{
			{Name: ".github"},
			{Name: "same"},
			{Name: "other"},
			{Name: "in-docs"},
			{Name: "old", Archived: true},
			{Name: "copy", Fork: true},
			{Name: "none"},
		},
		files: map[string]string{
			".github/.github/FUNDING.yml": global,
			"same/.github/FUNDING.yml":    global,
			"other/FUNDING.yml":           "github: someone\n",
			"in-docs/docs/FUNDING.yml":    global,
			"old/.github/FUNDING.yml":     "github: someone\n",
			"copy/.github/FUNDING.yml":    "github: someone\n",
		},
	}

	result, err := scan.Scan(gh, "me", scan.Options{})

	if err != nil {
		t.Fatal(err)
	}
	if result.Global != scan.GlobalPresent {
		t.Fatalf("expected global present, got %v", result.Global)
	}
	want := map[string]funding.Status{
		"same/.github/FUNDING.yml": funding.Identical,
		"other/FUNDING.yml":        funding.Differs,
		"in-docs/docs/FUNDING.yml": funding.Identical,
		"old/.github/FUNDING.yml":  funding.Archived,
		"copy/.github/FUNDING.yml": funding.Fork,
	}
	assertStatuses(t, result.Rows, want)
}

func TestScan_includeForksClassifiesForkContent(t *testing.T) {
	gh := fakeGitHub{
		repos: []scan.Repo{{Name: "copy", Fork: true}},
		files: map[string]string{"copy/.github/FUNDING.yml": global},
	}

	result, err := scan.Scan(gh, "me", scan.Options{Global: []byte(global), IncludeForks: true})

	if err != nil {
		t.Fatal(err)
	}
	assertStatuses(t, result.Rows, map[string]funding.Status{"copy/.github/FUNDING.yml": funding.Identical})
	if !result.Rows[0].File.Fork {
		t.Error("a compared fork must stay identifiable as a fork")
	}
}

func TestScan_globalStates(t *testing.T) {
	cases := map[string]struct {
		gh   fakeGitHub
		want scan.GlobalState
	}{
		"missing":    {fakeGitHub{}, scan.GlobalMissing},
		"private":    {fakeGitHub{repos: []scan.Repo{{Name: ".github", Private: true}}}, scan.GlobalPrivate},
		"no funding": {fakeGitHub{repos: []scan.Repo{{Name: ".github"}}}, scan.GlobalNoFunding},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			result, err := scan.Scan(tc.gh, "me", scan.Options{Global: []byte(global)})
			if err != nil {
				t.Fatal(err)
			}
			if result.Global != tc.want {
				t.Fatalf("expected %v, got %v", tc.want, result.Global)
			}
		})
	}
}

func TestGlobalState_values(t *testing.T) {
	cases := []struct {
		got  scan.GlobalState
		want scan.GlobalState
	}{
		{scan.GlobalMissing, "missing"},
		{scan.GlobalPrivate, "private"},
		{scan.GlobalNoFunding, "no FUNDING.yml"},
		{scan.GlobalPresent, "present"},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("expected %q, got %q", tc.want, tc.got)
		}
	}
}

func TestScan_withoutAnyGlobalFileFails(t *testing.T) {
	_, err := scan.Scan(fakeGitHub{}, "me", scan.Options{})
	if !errors.Is(err, scan.ErrNoGlobal) {
		t.Fatalf("expected ErrNoGlobal, got %v", err)
	}
}

func assertStatuses(t *testing.T, rows []scan.Row, want map[string]funding.Status) {
	t.Helper()
	if len(rows) != len(want) {
		t.Fatalf("expected %d rows, got %d: %+v", len(want), len(rows), rows)
	}
	for _, row := range rows {
		key := row.File.Repo + "/" + row.File.Path
		if status, ok := want[key]; !ok || status != row.Status {
			t.Errorf("%s: expected %v, got %v", key, want[key], row.Status)
		}
	}
}

// slowGitHub records how many GetFile calls run at the same time.
type slowGitHub struct {
	fakeGitHub
	inFlight, maxInFlight atomic.Int32
	mu                    sync.Mutex
}

func (s *slowGitHub) GetFile(owner, repo, path string) ([]byte, bool, error) {
	now := s.inFlight.Add(1)
	defer s.inFlight.Add(-1)
	s.mu.Lock()
	s.maxInFlight.Store(max(s.maxInFlight.Load(), now))
	s.mu.Unlock()
	time.Sleep(5 * time.Millisecond)
	return s.fakeGitHub.GetFile(owner, repo, path)
}

func TestScan_readsRepositoriesConcurrentlyInOrder(t *testing.T) {
	gh := &slowGitHub{fakeGitHub: fakeGitHub{files: map[string]string{".github/.github/FUNDING.yml": global}}}
	for i := range 20 {
		name := fmt.Sprintf("repo-%02d", i)
		gh.repos = append(gh.repos, scan.Repo{Name: name})
		gh.files[name+"/FUNDING.yml"] = global
	}
	gh.repos = append(gh.repos, scan.Repo{Name: ".github"})

	result, err := scan.Scan(gh, "me", scan.Options{})

	if err != nil {
		t.Fatal(err)
	}
	if gh.maxInFlight.Load() < 2 {
		t.Errorf("expected concurrent reads, got at most %d at once", gh.maxInFlight.Load())
	}
	for i, row := range result.Rows {
		if want := fmt.Sprintf("repo-%02d", i); row.File.Repo != want {
			t.Fatalf("row %d: expected %s, got %s", i, want, row.File.Repo)
		}
	}
}

type brokenFileGitHub struct{ fakeGitHub }

func (brokenFileGitHub) GetFile(_, repo, _ string) ([]byte, bool, error) {
	if repo == ".github" {
		return []byte(global), true, nil
	}
	return nil, false, errors.New("boom")
}

func TestScan_reportsFileReadErrors(t *testing.T) {
	gh := brokenFileGitHub{fakeGitHub{repos: []scan.Repo{{Name: ".github"}, {Name: "a"}, {Name: "b"}}}}
	if _, err := scan.Scan(gh, "me", scan.Options{}); err == nil {
		t.Fatal("expected the read error")
	}
}

func TestScan_diffShowsWhatTheGlobalFileChanges(t *testing.T) {
	gh := fakeGitHub{
		repos: []scan.Repo{{Name: "other"}},
		files: map[string]string{"other/FUNDING.yml": "github: someone\n"},
	}

	result, err := scan.Scan(gh, "me", scan.Options{Global: []byte(global)})

	if err != nil {
		t.Fatal(err)
	}
	if want := "-github: someone\n+github: me\n"; result.Rows[0].Diff.Text != want {
		t.Fatalf("expected the repository line removed and the global one added:\n%s\nwant:\n%s",
			result.Rows[0].Diff.Text, want)
	}
}

func TestReadGlobalFiles_returnsOnlyTheFilesPresent(t *testing.T) {
	gh := fakeGitHub{files: map[string]string{".github/.github/CODE_OF_CONDUCT.md": "be kind\n"}}

	files, err := scan.ReadGlobalFiles(gh, "me", []string{".github/CODE_OF_CONDUCT.md", ".github/SECURITY.md"})

	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || string(files[".github/CODE_OF_CONDUCT.md"]) != "be kind\n" {
		t.Fatalf("expected only the code of conduct, got %q", files)
	}
}

type unreadableGitHub struct{ fakeGitHub }

func (unreadableGitHub) GetFile(string, string, string) ([]byte, bool, error) {
	return nil, false, errors.New("boom")
}

func TestReadGlobalFiles_reportsReadErrors(t *testing.T) {
	gh := unreadableGitHub{}
	if _, err := scan.ReadGlobalFiles(gh, "me", []string{".github/SECURITY.md"}); err == nil {
		t.Fatal("expected the read error")
	}
}
