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
		Use:               "apply OWNER --FLAG FILE|URL...",
		Short:             "Publish default community health files, such as FUNDING.yml, to OWNER/.github",
		Args:              usageArgs(cobra.ExactArgs(1)),
		ValidArgsFunction: completeOwner,
	}
	sources := addHealthFlags(command.Flags())
	addDeprecatedAlias(command.Flags(), "global", "funding", env.Stderr)
	yes := addYesFlag(command.Flags())
	noColor := addNoColorFlag(command.Flags())
	command.RunE = func(_ *cobra.Command, args []string) error {
		env := env.colored(*noColor)
		if len(*sources) == 0 {
			return usageError(errors.New("give at least one file to publish"))
		}
		files, err := sources.read()
		if err != nil {
			return err
		}
		owner := args[0]
		start := time.Now()
		var state scan.GlobalState
		err = env.whileSpinning("Reading "+owner+"/"+scan.GlobalRepo, func() error {
			state, err = readCurrent(env.GitHub, owner, files)
			return err
		})
		if err != nil {
			return err
		}
		actions, err := plan.Apply(owner, state, files)
		if err != nil {
			return err
		}
		if err := carryOut(actions, *yes, env); err != nil {
			return err
		}
		env.reportTimeSpent("apply", start)
		return nil
	}
	return command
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
