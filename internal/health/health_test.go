package health_test

import (
	"testing"

	"github.com/edouard-lopez/github-funding/internal/health"
)

func TestKinds_haveUniqueFlagsAndPaths(t *testing.T) {
	flags, paths := map[string]bool{}, map[string]bool{}
	for _, kind := range health.Kinds {
		if flags[kind.Flag] || paths[kind.Path] {
			t.Errorf("duplicate kind %+v", kind)
		}
		flags[kind.Flag], paths[kind.Path] = true, true
	}
	if len(health.Kinds) != 9 {
		t.Errorf("expected the 9 files GitHub documents besides FUNDING.yml, got %d", len(health.Kinds))
	}
}

func TestKind_Target(t *testing.T) {
	codeOfConduct := kind(t, "code-of-conduct")
	issueTemplate := kind(t, "issue-template")
	cases := map[string]struct {
		kind   health.Kind
		source string
		want   string
	}{
		"single file ignores the source name": {codeOfConduct, "docs/conduct.md", ".github/CODE_OF_CONDUCT.md"},
		"folder keeps the file name":          {issueTemplate, "templates/bug.yml", ".github/ISSUE_TEMPLATE/bug.yml"},
		"folder keeps the name of a URL":      {issueTemplate, "https://example.org/t/config.yml?raw=1", ".github/ISSUE_TEMPLATE/config.yml"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := tc.kind.Target(tc.source); got != tc.want {
				t.Fatalf("expected %q, got %q", tc.want, got)
			}
		})
	}
}

func TestKind_Repeatable(t *testing.T) {
	if kind(t, "code-of-conduct").Repeatable() || !kind(t, "discussion-template").Repeatable() {
		t.Fatal("only folders take several files")
	}
}

func kind(t *testing.T, flag string) health.Kind {
	t.Helper()
	for _, kind := range health.Kinds {
		if kind.Flag == flag {
			return kind
		}
	}
	t.Fatalf("no kind with flag %q", flag)
	return health.Kind{}
}
