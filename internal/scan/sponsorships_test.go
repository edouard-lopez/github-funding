package scan_test

import (
	"fmt"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/scan"
)

func TestReadSponsorships_readsRepositoriesInBatches(t *testing.T) {
	var repos []scan.Repo
	for i := range 30 {
		repos = append(repos, scan.Repo{Name: fmt.Sprintf("r%d", i)})
	}
	queries := 0
	gh := fakeGitHub{repos: repos, sponsors: map[string]bool{"r0": true, "r29": true}, queries: &queries}

	enabled, err := scan.ReadSponsorships(gh, "me", repos)

	if err != nil {
		t.Fatal(err)
	}
	if queries != 2 {
		t.Errorf("expected 2 queries of at most 25 repositories, got %d", queries)
	}
	if len(enabled) != 30 || !enabled["r0"] || !enabled["r29"] || enabled["r1"] {
		t.Errorf("unexpected states: %v", enabled)
	}
}

func TestScan_listsRepositoriesWithTheSponsorButtonOff(t *testing.T) {
	gh := fakeGitHub{
		repos: []scan.Repo{
			{Name: scan.GlobalRepo}, {Name: "on"}, {Name: "off"},
			{Name: "old", Archived: true}, {Name: "copy", Fork: true},
		},
		files:    map[string]string{".github/.github/FUNDING.yml": global},
		sponsors: map[string]bool{"on": true},
	}

	result, err := scan.Scan(gh, "me", scan.Options{})

	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(result.SponsorshipsOff) != "[off]" {
		t.Fatalf("expected [off], got %v", result.SponsorshipsOff)
	}
}

func sponsorshipRepos() []scan.Repo {
	return []scan.Repo{
		{Name: "off"}, {Name: "on"}, {Name: "old", Archived: true},
		{Name: "copy", Fork: true}, {Name: scan.GlobalRepo},
	}
}

func TestSponsorshipsToChange_skipsArchivedForksAndGlobal(t *testing.T) {
	gh := fakeGitHub{sponsors: map[string]bool{"on": true}}

	off, err := scan.SponsorshipsToChange(gh, "me", sponsorshipRepos(), true, false)

	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(off) != "[off]" {
		t.Fatalf("expected [off], got %v", off)
	}
}

func TestSponsorshipsToChange_includeForks(t *testing.T) {
	gh := fakeGitHub{sponsors: map[string]bool{"on": true}}

	off, err := scan.SponsorshipsToChange(gh, "me", sponsorshipRepos(), true, true)

	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(off) != "[off copy]" {
		t.Fatalf("expected [off copy], got %v", off)
	}
}

func TestSponsorshipsToChange_findsTheButtonsToTurnOff(t *testing.T) {
	gh := fakeGitHub{sponsors: map[string]bool{"on": true, "copy": true}}

	on, err := scan.SponsorshipsToChange(gh, "me", sponsorshipRepos(), false, false)

	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(on) != "[on]" {
		t.Fatalf("expected [on], got %v", on)
	}
}
