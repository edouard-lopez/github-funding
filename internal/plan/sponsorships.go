package plan

// Sponsorships plans to turn the Sponsor button of each repository on or off.
// scan.SponsorshipsToChange finds the repositories in the other state.
func Sponsorships(owner string, repos []string, enabled bool) []Action {
	kind := DisableSponsorships
	if enabled {
		kind = EnableSponsorships
	}
	actions := make([]Action, len(repos))
	for i, repo := range repos {
		actions[i] = Action{Kind: kind, Owner: owner, Repo: repo}
	}
	return actions
}

func onOff(enabled bool) string {
	if enabled {
		return "on"
	}
	return "off"
}
