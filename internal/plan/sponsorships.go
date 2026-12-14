package plan

// Sponsorships plans to turn on the Sponsor button of each repository.
// scan.SponsorshipsOff finds the repositories where it is off.
func Sponsorships(owner string, repos []string) []Action {
	actions := make([]Action, len(repos))
	for i, repo := range repos {
		actions[i] = Action{Kind: EnableSponsorships, Owner: owner, Repo: repo}
	}
	return actions
}
