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
		return nil, &ghcli.HTTPError{Status: 404, Err: errors.New("gh: Not Found")}
	}
	answer, ok := f.answers[path]
	if !ok {
		return nil, errors.New("unexpected call: " + strings.Join(args, " "))
	}
	return []byte(answer), nil
}

// apiPath returns "PATH" for a GET call and "METHOD PATH" otherwise.
func apiPath(args []string) string {
	method, path := "GET", ""
	for i := 1; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "-X":
			method = args[i+1]
			i++
		case arg == "-H" || arg == "-f" || arg == "-F" || arg == "--jq":
			i++
		case strings.HasPrefix(arg, "-"):
		default:
			path = arg
		}
	}
	if method == "GET" {
		return path
	}
	return method + " " + path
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

func TestFindFiles_propagatesRunErrors(t *testing.T) {
	runner := &fakeRunner{}
	if _, err := ghcli.New(runner.run).FindFiles("o", []string{"r"}, []string{"FUNDING.yml"}); err == nil {
		t.Fatal("expected an error")
	}
}

func TestFindFiles_readsEveryPathOfEveryRepositoryInOneQuery(t *testing.T) {
	runner := &fakeRunner{answers: map[string]string{"graphql": `{"data": {
		"r0": {"f0": {"text": "github: a\n"}, "f1": null},
		"r1": {"f0": null, "f1": {"text": "github: b\n"}}}}`}}

	files, err := ghcli.New(runner.run).FindFiles("o", []string{"a", "b"}, []string{"FUNDING.yml", "docs/FUNDING.yml"})

	want := []scan.File{
		{Repo: "a", Path: "FUNDING.yml", Content: []byte("github: a\n")},
		{Repo: "b", Path: "docs/FUNDING.yml", Content: []byte("github: b\n")},
	}
	if err != nil || !reflect.DeepEqual(files, want) {
		t.Fatalf("got %q, %v; want %q", files, err, want)
	}
	args := strings.Join(runner.calls[0], " ")
	if len(runner.calls) != 1 || !strings.Contains(args, "-f r1=b") || !strings.Contains(args, "-f f1=HEAD:docs/FUNDING.yml") {
		t.Fatalf("expected one query passing names and paths as variables, got %q", runner.calls)
	}
}

func TestFindFiles_reportsGraphQLErrors(t *testing.T) {
	runner := &fakeRunner{answers: map[string]string{"graphql": `{"data": {"r0": null}, "errors": [{"message": "rate limited"}]}`}}

	_, err := ghcli.New(runner.run).FindFiles("o", []string{"a"}, []string{"FUNDING.yml"})

	if err == nil || !strings.Contains(err.Error(), "rate limited") {
		t.Fatalf("expected the GraphQL error, got %v", err)
	}
}
