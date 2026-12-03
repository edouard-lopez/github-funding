package ghcli_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/ghcli"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

// fakeRunner answers gh calls by matching the API path argument.
type fakeRunner struct {
	answers map[string]string
	missing map[string]bool
	calls   [][]string
}

func (f *fakeRunner) run(args ...string) ([]byte, error) {
	f.calls = append(f.calls, args)
	path := apiPath(args)
	if f.missing[path] {
		return nil, errors.New("gh: Not Found (HTTP 404)")
	}
	answer, ok := f.answers[path]
	if !ok {
		return nil, errors.New("unexpected call: " + strings.Join(args, " "))
	}
	return []byte(answer), nil
}

func apiPath(args []string) string {
	for i, arg := range args {
		if arg == "api" {
			for _, next := range args[i+1:] {
				if !strings.HasPrefix(next, "-") && !strings.Contains(next, ":") && !strings.HasPrefix(next, ".") {
					return next
				}
			}
		}
	}
	return ""
}

const repoLines = `{"name":"a","archived":false,"fork":false,"private":false}
{"name":"b","archived":true,"fork":true,"private":true}
`

func TestListRepos_endpointDependsOnOwnerKind(t *testing.T) {
	cases := map[string]struct {
		ownerType string
		endpoint  string
	}{
		"organization":       {"Organization", "orgs/acme/repos?type=all&per_page=100"},
		"authenticated user": {"User", "user/repos?affiliation=owner&visibility=all&per_page=100"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			owner := "acme"
			login := "acme"
			if tc.ownerType == "Organization" {
				login = "someone"
			}
			runner := &fakeRunner{answers: map[string]string{
				"users/acme": tc.ownerType + "\n",
				"user":       login + "\n",
				tc.endpoint:  repoLines,
			}}

			repos, err := ghcli.New(runner.run).ListRepos(owner)

			if err != nil {
				t.Fatal(err)
			}
			want := []scan.Repo{{Name: "a"}, {Name: "b", Archived: true, Fork: true, Private: true}}
			if !reflect.DeepEqual(repos, want) {
				t.Fatalf("expected %+v, got %+v", want, repos)
			}
		})
	}
}

func TestListRepos_otherUserUsesPublicEndpoint(t *testing.T) {
	runner := &fakeRunner{answers: map[string]string{
		"users/bob":                    "User\n",
		"user":                         "me\n",
		"users/bob/repos?per_page=100": repoLines,
	}}

	if _, err := ghcli.New(runner.run).ListRepos("bob"); err != nil {
		t.Fatal(err)
	}
}

func TestGetFile(t *testing.T) {
	runner := &fakeRunner{
		answers: map[string]string{"repos/o/r/contents/FUNDING.yml": "github: me\n"},
		missing: map[string]bool{"repos/o/r/contents/docs/FUNDING.yml": true},
	}
	client := ghcli.New(runner.run)

	content, found, err := client.GetFile("o", "r", "FUNDING.yml")
	if err != nil || !found || string(content) != "github: me\n" {
		t.Fatalf("expected file, got %q found=%v err=%v", content, found, err)
	}
	_, found, err = client.GetFile("o", "r", "docs/FUNDING.yml")
	if err != nil || found {
		t.Fatalf("expected not found, got found=%v err=%v", found, err)
	}
}

func TestGetRepo(t *testing.T) {
	runner := &fakeRunner{
		answers: map[string]string{"repos/o/.github": `{"name":".github","archived":false,"fork":false,"private":true}`},
		missing: map[string]bool{"repos/x/.github": true},
	}
	client := ghcli.New(runner.run)

	repo, found, err := client.GetRepo("o", ".github")
	if err != nil || !found || !repo.Private {
		t.Fatalf("expected private repo, got %+v found=%v err=%v", repo, found, err)
	}
	_, found, err = client.GetRepo("x", ".github")
	if err != nil || found {
		t.Fatalf("expected not found, got found=%v err=%v", found, err)
	}
}

func TestGetFile_propagatesOtherErrors(t *testing.T) {
	runner := &fakeRunner{}
	if _, _, err := ghcli.New(runner.run).GetFile("o", "r", "FUNDING.yml"); err == nil {
		t.Fatal("expected an error")
	}
}
