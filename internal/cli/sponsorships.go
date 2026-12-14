package cli

import (
	"time"

	"github.com/spf13/cobra"

	"github.com/edouard-lopez/github-funding/internal/plan"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

func newSponsorshipsCommand(env Env) *cobra.Command {
	command := &cobra.Command{
		Use:   "sponsorships OWNER",
		Short: "Turn on the Sponsor button of every repository of OWNER",
		Long: "A FUNDING.yml only fills the Sponsor button: GitHub shows it only in repositories " +
			"whose Sponsorships setting is on. sponsorships turns that setting on, directly since a " +
			"setting has no file to propose, in every repository but archived ones and forks.",
		Args:              usageArgs(cobra.ExactArgs(1)),
		ValidArgsFunction: completeOwner,
	}
	includeForks := command.Flags().Bool("forks", false, "turn it on in forks too")
	yes := addYesFlag(command.Flags())
	noColor := addNoColorFlag(command.Flags())
	command.RunE = func(_ *cobra.Command, args []string) error {
		env := env.colored(*noColor)
		owner := args[0]
		start := time.Now()
		var actions []plan.Action
		err := env.whileSpinning("Reading the Sponsor buttons of "+owner, func() error {
			repos, err := env.GitHub.ListRepos(owner)
			if err != nil {
				return err
			}
			off, err := scan.SponsorshipsOff(env.GitHub, owner, repos, *includeForks)
			actions = plan.Sponsorships(owner, off)
			return err
		})
		if err != nil {
			return err
		}
		if err := carryOut(actions, *yes, env); err != nil {
			return err
		}
		env.reportTimeSpent("sponsorships", start)
		return nil
	}
	return command
}
