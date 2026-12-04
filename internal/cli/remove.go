package cli

import (
	"time"

	"github.com/spf13/cobra"

	"github.com/edouard-lopez/github-funding/internal/plan"
)

func newRemoveCommand(env Env) *cobra.Command {
	command := &cobra.Command{
		Use:               "remove OWNER (REPO... | --all)",
		Short:             "Open pull requests to remove selected repositories' redundant FUNDING.yml files",
		Args:              usageArgs(cobra.MinimumNArgs(1)),
		ValidArgsFunction: completeOwner,
	}
	scanOpts := addScanFlags(command.Flags(), "allow removing from forks")
	addDeprecatedAlias(command.Flags(), "global", "funding", env.Stderr)
	all := command.Flags().Bool("all", false, "remove every FUNDING.yml that is not archived or a skipped fork")
	yes := addYesFlag(command.Flags())
	noColor := addNoColorFlag(command.Flags())
	command.RunE = func(_ *cobra.Command, args []string) error {
		env := env.colored(*noColor)
		owner := args[0]
		start := time.Now()
		result, err := scanOpts.scan(env, owner)
		if err != nil {
			return err
		}
		actions, err := plan.Removals(result, plan.Selection{Repos: args[1:], All: *all})
		if err != nil {
			return err
		}
		if err := carryOut(actions, *yes, env); err != nil {
			return err
		}
		env.reportTimeSpent("remove", start)
		return nil
	}
	return command
}
