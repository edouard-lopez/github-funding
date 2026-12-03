// Package ghcli reads GitHub through the `gh` command line tool,
// so the CLI reuses the user's existing `gh auth login`.
package ghcli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"slices"
	"strings"

	"github.com/edouard-lopez/github-funding/internal/scan"
)

const repoFields = "{name, archived, fork, private}"

// Runner runs `gh` with the given arguments and returns its stdout.
type Runner func(args ...string) ([]byte, error)

// Client implements scan.GitHub on top of a Runner.
type Client struct {
	run Runner
}

// New returns a Client that uses run to call gh.
func New(run Runner) Client {
	return Client{run: run}
}

// ExecGH runs the real gh binary. Error statuses of single API calls
// become an *HTTPError; paginated calls repeat headers per page, so
// they fail with gh's own error.
func ExecGH(args ...string) ([]byte, error) {
	paginated := slices.Contains(args, "--paginate")
	if !paginated {
		args = slices.Insert(slices.Clone(args), 1, "--include")
	}
	var stderr bytes.Buffer
	cmd := exec.Command("gh", args...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		err = fmt.Errorf("gh %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	if paginated {
		return out, err
	}
	return decodeResponse(out, err)
}

// ListRepos lists the repositories an owner owns, private ones included
// when the token can see them.
func (c Client) ListRepos(owner string) ([]scan.Repo, error) {
	endpoint, err := c.reposEndpoint(owner)
	if err != nil {
		return nil, err
	}
	out, err := c.run("api", "--paginate", endpoint, "--jq", ".[] | "+repoFields)
	if err != nil {
		return nil, err
	}
	return decodeRepos(out)
}

func (c Client) reposEndpoint(owner string) (string, error) {
	kind, _, err := c.ownerKind(owner)
	switch {
	case err != nil:
		return "", err
	case kind == organization:
		return "orgs/" + owner + "/repos?type=all&per_page=100", nil
	case kind == loggedInUser:
		return "user/repos?affiliation=owner&visibility=all&per_page=100", nil
	default:
		return "users/" + owner + "/repos?per_page=100", nil
	}
}

// ownerKind tells how an owner relates to the logged-in gh user.
type ownerKind string

const (
	organization ownerKind = "organization"
	loggedInUser ownerKind = "logged-in user"
	otherUser    ownerKind = "other user"
)

// ownerKind returns the kind of owner, and the gh login when owner is a user.
func (c Client) ownerKind(owner string) (ownerKind, string, error) {
	accountType, err := c.text("users/"+owner, ".type")
	if err != nil {
		return "", "", err
	}
	if accountType == "Organization" {
		return organization, "", nil
	}
	login, err := c.text("user", ".login")
	if err != nil {
		return "", "", err
	}
	if strings.EqualFold(login, owner) {
		return loggedInUser, login, nil
	}
	return otherUser, login, nil
}

// GetRepo reads one repository. found is false when it does not exist.
func (c Client) GetRepo(owner, name string) (scan.Repo, bool, error) {
	out, err := c.run("api", repoEndpoint(owner, name), "--jq", repoFields)
	if isNotFound(err) {
		return scan.Repo{}, false, nil
	}
	if err != nil {
		return scan.Repo{}, false, err
	}
	repos, err := decodeRepos(out)
	if err != nil || len(repos) != 1 {
		return scan.Repo{}, false, fmt.Errorf("unexpected answer for %s/%s: %q", owner, name, out)
	}
	return repos[0], true, nil
}

// GetFile reads a file from the default branch. found is false when it does not exist.
func (c Client) GetFile(owner, repo, path string) ([]byte, bool, error) {
	out, err := c.run("api", "-H", "Accept: application/vnd.github.raw", repoEndpoint(owner, repo)+"/contents/"+path)
	if isNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return out, true, nil
}

// text calls a GitHub endpoint and returns the trimmed jq result.
func (c Client) text(endpoint, jq string, extra ...string) (string, error) {
	out, err := c.run(append([]string{"api", endpoint, "--jq", jq}, extra...)...)
	return strings.TrimSpace(string(out)), err
}

// repoEndpoint is the API path of a repository.
func repoEndpoint(owner, repo string) string {
	return "repos/" + owner + "/" + repo
}

func isNotFound(err error) bool {
	var httpErr *HTTPError
	return errors.As(err, &httpErr) && httpErr.Status == http.StatusNotFound
}

type repoJSON struct {
	Name     string `json:"name"`
	Archived bool   `json:"archived"`
	Fork     bool   `json:"fork"`
	Private  bool   `json:"private"`
}

func decodeRepos(out []byte) ([]scan.Repo, error) {
	decoder := json.NewDecoder(bytes.NewReader(out))
	var repos []scan.Repo
	for {
		var r repoJSON
		err := decoder.Decode(&r)
		if errors.Is(err, io.EOF) {
			return repos, nil
		}
		if err != nil {
			return nil, fmt.Errorf("decode repositories: %w", err)
		}
		repos = append(repos, scan.Repo{Name: r.Name, Archived: r.Archived, Fork: r.Fork, Private: r.Private})
	}
}
