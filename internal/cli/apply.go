package cli

import (
	"time"

	"github.com/edouard-lopez/github-funding/internal/plan"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

func runApply(args []string, env Env) error {
	flags := newFlagSet("apply")
	sources := addHealthFlags(flags)
	yes := addYesFlag(flags)
	noColor := addNoColorFlag(flags)

	positional, err := parseArgs(flags, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 || len(*sources) == 0 {
		return errUsage
	}
	files, err := sources.read()
	if err != nil {
		return err
	}
	env.Color = env.Color && !*noColor
	owner := positional[0]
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
