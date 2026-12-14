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
	repos    []scan.Repo
	files    map[string]string // key: "repo/path"
	sponsors map[string]bool   // repositories with the Sponsor button on
	queries  *int              // counts Sponsorships calls when set
}

func (f fakeGitHub) Sponsorships(_ string, repos []string) (map[string]bool, error) {
	if f.queries != nil {
		*f.queries++
	}
	enabled := map[string]bool{}
	for _, repo := range repos {
		enabled[repo] = f.sponsors[repo]
	}
	return enabled, nil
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

func (f fakeGitHub) FindFiles(_ string, repos, paths []string) ([]scan.File, error) {
	var found []scan.File
	for _, repo := range repos {
		for _, path := range paths {
			if content, ok := f.files[repo+"/"+path]; ok {
				found = append(found, scan.File{Repo: repo, Path: path, Content: []byte(content)})
			}
		}
	}
	return found, nil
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

// slowGitHub records how many FindFiles calls run at the same time,
// and the largest batch of repositories one call reads.
type slowGitHub struct {
	fakeGitHub
	inFlight, maxInFlight, maxBatch atomic.Int32
	mu                              sync.Mutex
}

func (s *slowGitHub) FindFiles(owner string, repos, paths []string) ([]scan.File, error) {
	now := s.inFlight.Add(1)
	defer s.inFlight.Add(-1)
	s.mu.Lock()
	s.maxInFlight.Store(max(s.maxInFlight.Load(), now))
	s.maxBatch.Store(max(s.maxBatch.Load(), int32(len(repos))))
	s.mu.Unlock()
	time.Sleep(5 * time.Millisecond)
	return s.fakeGitHub.FindFiles(owner, repos, paths)
}

func TestScan_readsRepositoriesInConcurrentBatchesInOrder(t *testing.T) {
	gh := &slowGitHub{fakeGitHub: fakeGitHub{files: map[string]string{".github/.github/FUNDING.yml": global}}}
	for i := range 60 {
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
	if batch := gh.maxBatch.Load(); batch < 2 || batch > 25 {
		t.Errorf("expected batches of 2 to 25 repositories, got %d", batch)
	}
	if len(result.Rows) != 60 {
		t.Fatalf("expected 60 rows, got %d", len(result.Rows))
	}
	for i, row := range result.Rows {
		if want := fmt.Sprintf("repo-%02d", i); row.File.Repo != want {
			t.Fatalf("row %d: expected %s, got %s", i, want, row.File.Repo)
		}
	}
}

type brokenFileGitHub struct{ fakeGitHub }

func (brokenFileGitHub) FindFiles(_ string, repos, paths []string) ([]scan.File, error) {
	if repos[0] == ".github" {
		return []scan.File{{Repo: ".github", Path: paths[0], Content: []byte(global)}}, nil
	}
	return nil, errors.New("boom")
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

func (unreadableGitHub) FindFiles(string, []string, []string) ([]scan.File, error) {
	return nil, errors.New("boom")
}

func TestReadGlobalFiles_reportsReadErrors(t *testing.T) {
	gh := unreadableGitHub{}
	if _, err := scan.ReadGlobalFiles(gh, "me", []string{".github/SECURITY.md"}); err == nil {
		t.Fatal("expected the read error")
	}
}
