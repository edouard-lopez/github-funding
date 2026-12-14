package cli

import (
	"errors"
	"fmt"
	"slices"

	"github.com/spf13/pflag"

	"github.com/edouard-lopez/github-funding/internal/plan"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

// sponsorshipFlags turn the Sponsor button of selected repositories on or off.
type sponsorshipFlags struct {
	enable, disable, all, includeForks *bool
}

func addSponsorshipFlags(flags *pflag.FlagSet) sponsorshipFlags {
	return sponsorshipFlags{
		enable:       flags.Bool("enable-sponsorships", false, "turn on the Sponsor button of REPO... or --all"),
		disable:      flags.Bool("disable-sponsorships", false, "turn off the Sponsor button of REPO... or --all"),
		all:          flags.Bool("all", false, "with a sponsorships flag, target every repository but archived ones and forks"),
		includeForks: flags.Bool("forks", false, "with a sponsorships flag, target forks too"),
	}
}

func (f sponsorshipFlags) set() bool { return *f.enable || *f.disable }

// check rejects a selection without a sponsorships flag, or a flag without a selection.
func (f sponsorshipFlags) check(repos []string) error {
	selected := *f.all || len(repos) > 0
	switch {
	case *f.enable && *f.disable:
		return usageError(errors.New("give --enable-sponsorships or --disable-sponsorships, not both"))
	case f.set() && !selected:
		return usageError(errors.New("select repositories, or pass --all"))
	case !f.set() && selected:
		return usageError(errors.New("REPO... and --all need --enable-sponsorships or --disable-sponsorships"))
	}
	return nil
}

// plan lists the selected repositories whose Sponsor button is in the other state.
func (f sponsorshipFlags) plan(gh scan.GitHub, owner string, names []string) ([]plan.Action, error) {
	repos, err := gh.ListRepos(owner)
	if err != nil {
		return nil, fmt.Errorf("list repositories of %s: %w", owner, err)
	}
	if !*f.all {
		if repos, err = pickRepos(repos, names); err != nil {
			return nil, err
		}
	}
	toChange, err := scan.SponsorshipsToChange(gh, owner, repos, *f.enable, *f.includeForks)
	return plan.Sponsorships(owner, toChange, *f.enable), err
}

func pickRepos(repos []scan.Repo, names []string) ([]scan.Repo, error) {
	var picked []scan.Repo
	for _, name := range names {
		i := slices.IndexFunc(repos, func(repo scan.Repo) bool { return repo.Name == name })
		if i < 0 {
			return nil, fmt.Errorf("no repository named %s", name)
		}
		picked = append(picked, repos[i])
	}
	return picked, nil
}
