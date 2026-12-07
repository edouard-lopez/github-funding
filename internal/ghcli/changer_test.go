package ghcli_test

import (
	"encoding/base64"
	"slices"
	"strings"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/ghcli"
	"github.com/edouard-lopez/github-funding/internal/plan"
)

func hasArg(call []string, want string) bool {
	return slices.Contains(call, want)
}

func callTo(t *testing.T, calls [][]string, key string) []string {
	t.Helper()
	for _, call := range calls {
		if apiPath(call) == key {
			return call
		}
	}
	t.Fatalf("no call to %q in %v", key, calls)
	return nil
}

const (
	branchRef = "repos/o/r/git/ref/heads/" + plan.Branch
	openPRs   = "repos/o/r/pulls?head=o:" + plan.Branch + "&state=open"
)

// proposeRunner answers as GitHub does for a repository without the branch nor the PR.
func proposeRunner() *fakeRunner {
	return &fakeRunner{missing: map[string]bool{branchRef: true}, answers: map[string]string{
		openPRs:                        "\n",
		"repos/o/r":                    "main\n",
		"repos/o/r/git/ref/heads/main": "base-sha\n",
		"POST repos/o/r/git/refs":      "{}",
		"repos/o/r/contents/FUNDING.yml?ref=" + plan.Branch: "file-sha\n",
		"DELETE repos/o/r/contents/FUNDING.yml":             "{}",
		"PUT repos/o/r/contents/FUNDING.yml":                "{}",
		"POST repos/o/r/pulls":                              "https://github.com/o/r/pull/7\n",
	}}
}

func TestProposeChange_deletesFileThroughAReadyPR(t *testing.T) {
	runner := proposeRunner()

	url, err := ghcli.New(runner.run).ProposeChange("o", "r", plan.Change{Path: "FUNDING.yml", Title: "t", Body: "b"})

	if err != nil {
		t.Fatal(err)
	}
	if url != "https://github.com/o/r/pull/7" {
		t.Fatalf("unexpected url %q", url)
	}
	branch := callTo(t, runner.calls, "POST repos/o/r/git/refs")
	if !hasArg(branch, "ref=refs/heads/"+plan.Branch) || !hasArg(branch, "sha=base-sha") {
		t.Errorf("branch not created from main: %v", branch)
	}
	del := callTo(t, runner.calls, "DELETE repos/o/r/contents/FUNDING.yml")
	if !hasArg(del, "sha=file-sha") || !hasArg(del, "branch="+plan.Branch) {
		t.Errorf("unexpected delete call: %v", del)
	}
	pr := callTo(t, runner.calls, "POST repos/o/r/pulls")
	if !hasArg(pr, "base=main") || !hasArg(pr, "head="+plan.Branch) || !hasArg(pr, "draft=false") {
		t.Errorf("PR must target main and be ready for review: %v", pr)
	}
}

func TestProposeChange_writesNewFile(t *testing.T) {
	runner := proposeRunner()
	runner.missing["repos/o/r/contents/FUNDING.yml?ref="+plan.Branch] = true

	change := plan.Change{Path: "FUNDING.yml", Content: []byte("github: me\n")}

	_, err := ghcli.New(runner.run).ProposeChange("o", "r", change)

	if err != nil {
		t.Fatal(err)
	}
	put := callTo(t, runner.calls, "PUT repos/o/r/contents/FUNDING.yml")
	want := "content=" + base64.StdEncoding.EncodeToString([]byte("github: me\n"))
	if !hasArg(put, want) {
		t.Errorf("missing %s in %v", want, put)
	}
	for _, arg := range put {
		if strings.HasPrefix(arg, "sha=") {
			t.Errorf("a new file must not send a sha: %v", put)
		}
	}
}

func TestCreatePublicRepo(t *testing.T) {
	cases := map[string]struct {
		ownerType, endpoint string
	}{
		"organization": {"Organization", "POST orgs/acme/repos"},
		"user":         {"User", "POST user/repos"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			runner := &fakeRunner{answers: map[string]string{
				"users/acme": tc.ownerType + "\n",
				"user":       "acme\n",
				tc.endpoint:  "{}",
			}}

			if err := ghcli.New(runner.run).CreatePublicRepo("acme", ".github"); err != nil {
				t.Fatal(err)
			}

			create := callTo(t, runner.calls, tc.endpoint)
			for _, want := range []string{"name=.github", "private=false", "auto_init=true"} {
				if !hasArg(create, want) {
					t.Errorf("missing %s in %v", want, create)
				}
			}
		})
	}
}

func TestCreatePublicRepo_refusesAnotherUser(t *testing.T) {
	runner := &fakeRunner{answers: map[string]string{"users/bob": "User\n", "user": "me\n"}}
	if err := ghcli.New(runner.run).CreatePublicRepo("bob", ".github"); err == nil {
		t.Fatal("expected an error when creating a repository for another user")
	}
}

func TestProposeChange_reusesExistingBranchAndPR(t *testing.T) {
	runner := proposeRunner()
	runner.missing = nil
	runner.answers[branchRef] = "branch-sha\n"
	runner.answers[openPRs] = "https://github.com/o/r/pull/3\n"

	url, err := ghcli.New(runner.run).ProposeChange("o", "r", plan.Change{Path: "FUNDING.yml"})

	if err != nil {
		t.Fatal(err)
	}
	if url != "https://github.com/o/r/pull/3" {
		t.Fatalf("expected the existing PR, got %q", url)
	}
	for _, call := range runner.calls {
		if path := apiPath(call); path == "POST repos/o/r/git/refs" || path == "POST repos/o/r/pulls" {
			t.Errorf("must not recreate the branch or the PR: %v", call)
		}
	}
	callTo(t, runner.calls, "DELETE repos/o/r/contents/FUNDING.yml")
}

// A re-run finds the file already deleted on the branch of its open PR.
func TestProposeChange_rerunOfADeletionReusesThePR(t *testing.T) {
	runner := proposeRunner()
	runner.missing = map[string]bool{"repos/o/r/contents/FUNDING.yml?ref=" + plan.Branch: true}
	runner.answers[branchRef] = "branch-sha\n"
	runner.answers[openPRs] = "https://github.com/o/r/pull/3\n"

	url, err := ghcli.New(runner.run).ProposeChange("o", "r", plan.Change{Path: "FUNDING.yml"})

	if err != nil || url != "https://github.com/o/r/pull/3" {
		t.Fatalf("expected the existing PR, got %q, %v", url, err)
	}
	for _, call := range runner.calls {
		if apiPath(call) == "DELETE repos/o/r/contents/FUNDING.yml" {
			t.Errorf("must not delete a file the branch no longer has: %v", call)
		}
	}
}
