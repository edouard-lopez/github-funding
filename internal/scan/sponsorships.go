package scan

import (
	"fmt"
	"maps"
	"slices"
)

// ReadSponsorships tells, for each repository, whether its Sponsor button
// is on, reading reposPerQuery repositories per query.
func ReadSponsorships(gh GitHub, owner string, repos []Repo) (map[string]bool, error) {
	enabled := make(map[string]bool, len(repos))
	for batch := range slices.Chunk(repos, reposPerQuery) {
		names := make([]string, len(batch))
		for i, repo := range batch {
			names[i] = repo.Name
		}
		states, err := gh.Sponsorships(owner, names)
		if err != nil {
			return nil, fmt.Errorf("read Sponsor buttons of %s: %w", owner, err)
		}
		maps.Copy(enabled, states)
	}
	return enabled, nil
}

// SponsorshipsToChange lists the repositories whose Sponsor button is not
// in the enabled state. FUNDING.yml only fills the button: GitHub shows it
// only when the repository's Sponsorships setting is on. Archived
// repositories are read-only and the .github repository only holds
// defaults, so both are left out; forks too, unless includeForks.
func SponsorshipsToChange(gh GitHub, owner string, repos []Repo, enabled, includeForks bool) ([]string, error) {
	targets := slices.DeleteFunc(slices.Clone(repos), func(repo Repo) bool {
		return repo.Archived || repo.Name == GlobalRepo || (repo.Fork && !includeForks)
	})
	states, err := ReadSponsorships(gh, owner, targets)
	if err != nil {
		return nil, err
	}
	var toChange []string
	for _, repo := range targets {
		if states[repo.Name] != enabled {
			toChange = append(toChange, repo.Name)
		}
	}
	return toChange, nil
}
