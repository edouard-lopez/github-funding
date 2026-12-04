package cli

import (
	"time"

	"github.com/edouard-lopez/github-funding/internal/plan"
)

func runRemove(args []string, env Env) error {
	flags := newFlagSet("remove")
	scanOpts := addScanFlags(flags, "allow removing from forks")
	all := flags.Bool("all", false, "remove every FUNDING.yml that is not archived or a skipped fork")
	yes := addYesFlag(flags)
	noColor := addNoColorFlag(flags)

	positional, err := parseArgs(flags, args)
	if err != nil {
		return err
	}
	if len(positional) == 0 {
		return errUsage
	}
	env.Color = env.Color && !*noColor
	owner := positional[0]
	start := time.Now()
	result, err := scanOpts.scan(env, owner)
	if err != nil {
		return err
	}
	actions, err := plan.Removals(result, plan.Selection{Repos: positional[1:], All: *all})
	if err != nil {
		return err
	}
	if err := carryOut(actions, *yes, env); err != nil {
		return err
	}
	env.reportTimeSpent("remove", start)
	return nil
}
