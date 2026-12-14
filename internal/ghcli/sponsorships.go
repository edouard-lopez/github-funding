package ghcli

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Sponsorships tells, for each repository, whether its Sponsor button is on.
// Only GraphQL exposes the setting: REST and `gh repo edit` do not.
// One query reads every repository.
func (c Client) Sponsorships(owner string, repos []string) (map[string]bool, error) {
	args := []string{"api", "graphql", "-f", "owner=" + owner}
	variables := []string{"$owner: String!"}
	var fields strings.Builder
	for i, repo := range repos {
		r := alias("r", i)
		args = append(args, "-f", r+"="+repo)
		variables = append(variables, "$"+r+": String!")
		fmt.Fprintf(&fields, "%s: repository(owner: $owner, name: $%s) { hasSponsorshipsEnabled } ", r, r)
	}
	query := fmt.Sprintf("query(%s) { %s}", strings.Join(variables, ", "), fields.String())

	var data map[string]*struct{ HasSponsorshipsEnabled bool }
	if err := c.graphQL(append(args, "-f", "query="+query), &data); err != nil {
		return nil, err
	}
	enabled := make(map[string]bool, len(repos))
	for i, repo := range repos {
		if state := data[alias("r", i)]; state != nil {
			enabled[repo] = state.HasSponsorshipsEnabled
		}
	}
	return enabled, nil
}

// EnableSponsorships turns on the Sponsor button of one repository.
func (c Client) EnableSponsorships(owner, repo string) error {
	var found struct{ Repository *struct{ ID string } }
	err := c.graphQL([]string{"api", "graphql", "-f", "owner=" + owner, "-f", "name=" + repo,
		"-f", "query=query($owner: String!, $name: String!) { repository(owner: $owner, name: $name) { id } }",
	}, &found)
	if err != nil {
		return err
	}
	if found.Repository == nil {
		return fmt.Errorf("%s/%s not found", owner, repo)
	}
	return c.graphQL([]string{"api", "graphql", "-f", "id=" + found.Repository.ID,
		"-f", "query=mutation($id: ID!) { updateRepository(input: {repositoryId: $id, hasSponsorshipsEnabled: true}) { repository { hasSponsorshipsEnabled } } }",
	}, &struct{}{})
}

// graphQL runs a gh GraphQL call and decodes its data into data. GraphQL
// reports failures in an errors list, often with a 200 status.
func (c Client) graphQL(args []string, data any) error {
	out, err := c.run(args...)
	if err != nil {
		return err
	}
	var answer struct {
		Data   json.RawMessage
		Errors []struct{ Message string }
	}
	if err := json.Unmarshal(out, &answer); err != nil {
		return fmt.Errorf("decode GraphQL answer: %w", err)
	}
	if len(answer.Errors) > 0 {
		return errors.New(answer.Errors[0].Message)
	}
	if len(answer.Data) == 0 || string(answer.Data) == "null" {
		return nil
	}
	return json.Unmarshal(answer.Data, data)
}
