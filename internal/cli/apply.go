package cli

import (
	"errors"
	"time"

	"github.com/spf13/cobra"

	"github.com/edouard-lopez/github-funding/internal/plan"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

func newApplyCommand(env Env) *cobra.Command {
	command := &cobra.Command{
		Use:   "apply OWNER [REPO...] [--FLAG FILE|URL...] [--enable-sponsorships | --disable-sponsorships]",
		Short: "Publish default community health files, such as FUNDING.yml, to OWNER/.github",
		Long: "Publish default community health files, such as FUNDING.yml, to OWNER/.github through a pull request.\n\n" +
			"A FUNDING.yml only fills the Sponsor button: GitHub shows it only in repositories whose " +
			"Sponsorships setting is on. --enable-sponsorships and --disable-sponsorships change that " +
			"setting directly, since a setting has no file to propose, in REPO... or with --all.",
		Args:              usageArgs(cobra.MinimumNArgs(1)),
		ValidArgsFunction: completeOwner,
	}
	sources := addHealthFlags(command.Flags())
	addDeprecatedAlias(command.Flags(), "global", "funding", env.Stderr)
	sponsorships := addSponsorshipFlags(command.Flags())
	yes := addYesFlag(command.Flags())
	noColor := addNoColorFlag(command.Flags())
	command.RunE = func(_ *cobra.Command, args []string) error {
		env := env.colored(*noColor)
		owner, repos := args[0], args[1:]
		if err := sponsorships.check(repos); err != nil {
			return err
		}
		if len(*sources) == 0 && !sponsorships.set() {
			return usageError(errors.New("give at least one file to publish, or a sponsorships flag"))
		}
		start := time.Now()
		var actions []plan.Action
		if len(*sources) > 0 {
			published, err := planPublication(env, owner, sources)
			if err != nil {
				return err
			}
			actions = published
		}
		if sponsorships.set() {
			var switched []plan.Action
			err := env.whileSpinning("Reading the Sponsor buttons of "+owner, func() (err error) {
				switched, err = sponsorships.plan(env.GitHub, owner, repos)
				return err
			})
			if err != nil {
				return err
			}
			actions = append(actions, switched...) // publish FUNDING.yml before showing the button
		}
		if err := carryOut(actions, *yes, env); err != nil {
			return err
		}
		env.reportTimeSpent("apply", start)
		return nil
	}
	return command
}

// planPublication plans the pull request that publishes the given files.
func planPublication(env Env, owner string, from *sources) ([]plan.Action, error) {
	files, err := from.read()
	if err != nil {
		return nil, err
	}
	var state scan.GlobalState
	err = env.whileSpinning("Reading "+owner+"/"+scan.GlobalRepo, func() error {
		state, err = readCurrent(env.GitHub, owner, files)
		return err
	})
	if err != nil {
		return nil, err
	}
	return plan.Apply(owner, state, files)
}

// readCurrent fills each file's Current from the owner's .github repository,
// when it is public.
func readCurrent(gh scan.GitHub, owner string, files []plan.File) (scan.GlobalState, error) {
	state, _, err := scan.ReadGlobal(gh, owner)
	if err != nil || state == scan.GlobalMissing || state == scan.GlobalPrivate {
		return state, err
	}
	paths := make([]string, len(files))
	for i, file := range files {
		paths[i] = file.Path
	}
	current, err := scan.ReadGlobalFiles(gh, owner, paths)
	for i := range files {
		files[i].Current = current[files[i].Path]
	}
	return state, err
}
