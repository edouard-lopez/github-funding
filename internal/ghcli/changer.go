package ghcli

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/edouard-lopez/github-funding/internal/plan"
)

const globalRepoDescription = "Default community health files, such as FUNDING.yml"

// CreatePublicRepo creates a public repository with an initial commit,
// so a pull request can target its default branch.
func (c Client) CreatePublicRepo(owner, name string) error {
	endpoint, err := c.createRepoEndpoint(owner)
	if err != nil {
		return err
	}
	_, err = c.run("api", "-X", "POST", endpoint,
		"-f", "name="+name,
		"-f", "description="+globalRepoDescription,
		"-F", "private=false",
		"-F", "auto_init=true")
	return err
}

func (c Client) createRepoEndpoint(owner string) (string, error) {
	kind, err := c.text("users/"+owner, ".type")
	if err != nil {
		return "", err
	}
	if kind == "Organization" {
		return "orgs/" + owner + "/repos", nil
	}
	login, err := c.text("user", ".login")
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(login, owner) {
		return "", fmt.Errorf("cannot create a repository for user %s while logged in as %s", owner, login)
	}
	return "user/repos", nil
}

// ProposeChange opens a ready-for-review pull request that writes
// change.Content to change.Path, or deletes it when Content is nil.
func (c Client) ProposeChange(owner, repo string, change plan.Change) (string, error) {
	base, err := c.text("repos/"+owner+"/"+repo, ".default_branch")
	if err != nil {
		return "", err
	}
	if err := c.createBranch(owner, repo, base); err != nil {
		return "", err
	}
	if err := c.commitChange(owner, repo, change); err != nil {
		return "", err
	}
	return c.text("repos/"+owner+"/"+repo+"/pulls", ".html_url",
		"-X", "POST",
		"-f", "title="+change.Title,
		"-f", "body="+change.Body,
		"-f", "head="+plan.Branch,
		"-f", "base="+base,
		"-F", "draft=false")
}

func (c Client) createBranch(owner, repo, base string) error {
	sha, err := c.text("repos/"+owner+"/"+repo+"/git/ref/heads/"+base, ".object.sha")
	if err != nil {
		return err
	}
	_, err = c.run("api", "-X", "POST", "repos/"+owner+"/"+repo+"/git/refs",
		"-f", "ref=refs/heads/"+plan.Branch,
		"-f", "sha="+sha)
	return err
}

func (c Client) commitChange(owner, repo string, change plan.Change) error {
	contents := "repos/" + owner + "/" + repo + "/contents/" + change.Path
	sha, err := c.text(contents+"?ref="+plan.Branch, ".sha")
	exists := !isNotFound(err)
	if err != nil && exists {
		return err
	}
	args := []string{"api", contents, "-f", "message=" + change.Title, "-f", "branch=" + plan.Branch}
	if exists {
		args = append(args, "-f", "sha="+sha)
	}
	if change.Content == nil {
		args = append(args, "-X", "DELETE")
	} else {
		args = append(args, "-X", "PUT", "-f", "content="+base64.StdEncoding.EncodeToString(change.Content))
	}
	_, err = c.run(args...)
	return err
}
