package cli_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/health"
)

func TestApply_requiresAFile(t *testing.T) {
	code, _, errOut, _ := runChange(t, withGlobalAndOther(), "apply", "me")
	if code != 2 || !strings.Contains(errOut, "usage") {
		t.Fatalf("expected usage, got code=%d err=%q", code, errOut)
	}
}

func TestApply_proposesUpdatedGlobal(t *testing.T) {
	global := writeFile(t, "github: [me, you]\n")

	code, _, errOut, changer := runChange(t, withGlobalAndOther(), "apply", "me", "--funding", global, "--yes")

	if code != 0 {
		t.Fatalf("expected success, got %d: %s", code, errOut)
	}
	if got := strings.Join(changer.calls, ","); got != "pr me/.github .github/FUNDING.yml" {
		t.Fatalf("unexpected calls %s", got)
	}
}

func writeNamedFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestApply_publishesHealthFilesFromFilesAndURLs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("name: Bug\n"))
	}))
	defer server.Close()

	code, _, errOut, changer := runChange(t, withGlobalAndOther(), "apply", "me",
		"--security", writeNamedFile(t, "SECURITY.md", "# Security\n"),
		"--issue-template", server.URL+"/templates/bug.yml",
		"--issue-template", writeNamedFile(t, "config.yml", "blank_issues_enabled: false\n"),
		"--yes")

	if code != 0 {
		t.Fatalf("expected success, got %d: %s", code, errOut)
	}
	want := "pr me/.github .github/SECURITY.md," +
		"pr me/.github .github/ISSUE_TEMPLATE/bug.yml," +
		"pr me/.github .github/ISSUE_TEMPLATE/config.yml"
	if got := strings.Join(changer.calls, ","); got != want {
		t.Fatalf("calls\n got %s\nwant %s", got, want)
	}
}

func TestApply_reportsAnUnreachableURL(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	code, _, errOut, _ := runChange(t, withGlobalAndOther(), "apply", "me", "--support", server.URL+"/SUPPORT.md")

	if code != 1 || !strings.Contains(errOut, "404") {
		t.Fatalf("expected a 404 error, got code=%d err=%q", code, errOut)
	}
}

func TestApply_validatesAGlobalURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("gihub: me\n"))
	}))
	defer server.Close()

	code, _, errOut, _ := runChange(t, withGlobalAndOther(), "apply", "me", "--funding", server.URL+"/FUNDING.yml")

	if code != 1 || !strings.Contains(errOut, `unknown key "gihub"`) {
		t.Fatalf("expected a validation error, got code=%d err=%q", code, errOut)
	}
}

func TestApply_helpListsAFlagPerHealthFile(t *testing.T) {
	_, out, errOut, _ := runChange(t, nil, "apply", "-h")

	for _, kind := range health.Kinds {
		if !strings.Contains(out+errOut, "-"+kind.Flag+" ") {
			t.Errorf("help misses --%s:\n%s", kind.Flag, out+errOut)
		}
	}
}

func TestApply_inSyncDoesNothing(t *testing.T) {
	global := writeFile(t, "github: me\n")

	code, out, _, changer := runChange(t, withGlobalAndOther(), "apply", "me", "--funding", global, "--yes")

	if code != 0 || len(changer.calls) != 0 || !strings.Contains(out, "nothing to do") {
		t.Fatalf("expected no change, got code=%d calls=%v out=%q", code, changer.calls, out)
	}
}
