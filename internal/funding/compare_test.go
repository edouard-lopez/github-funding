package funding_test

import (
	"testing"

	"github.com/edouard-lopez/github-funding/internal/funding"
)

const global = `
github: octocat # comment
ko_fi:
custom: ['https://example.org/donate']
`

func TestClassify(t *testing.T) {
	cases := map[string]struct {
		repo funding.RepoFile
		want funding.Status
	}{
		"same content, other comments and empty keys": {
			funding.RepoFile{Content: []byte("custom: [https://example.org/donate]\ngithub: [octocat]\n")},
			funding.Identical,
		},
		"different value": {
			funding.RepoFile{Content: []byte("github: someone-else\n")},
			funding.Differs,
		},
		"archived wins over content": {
			funding.RepoFile{Archived: true, Content: []byte("github: someone-else\n")},
			funding.Archived,
		},
		"fork wins over content": {
			funding.RepoFile{Fork: true, Content: []byte("github: someone-else\n")},
			funding.Fork,
		},
		"invalid yaml counts as differs": {
			funding.RepoFile{Content: []byte("github: [unclosed")},
			funding.Differs,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := funding.Classify([]byte(global), tc.repo); got != tc.want {
				t.Fatalf("expected %v, got %v", tc.want, got)
			}
		})
	}
}

func TestStatus_values(t *testing.T) {
	cases := []struct {
		got  funding.Status
		want funding.Status
	}{
		{funding.Identical, "identical"},
		{funding.Differs, "differs"},
		{funding.Archived, "archived"},
		{funding.Fork, "fork"},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("expected %q, got %q", tc.want, tc.got)
		}
	}
}

func TestEquivalent(t *testing.T) {
	cases := map[string]struct {
		other string
		want  bool
	}{
		"same platforms, other formatting": {"custom: [https://example.org/donate]\ngithub: [octocat]\n", true},
		"different value":                  {"github: someone-else\n", false},
		"invalid yaml":                     {"github: [unclosed", false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := funding.Equivalent([]byte(global), []byte(tc.other)); got != tc.want {
				t.Fatalf("expected %v, got %v", tc.want, got)
			}
		})
	}
}

func TestStatus_Removable(t *testing.T) {
	cases := map[funding.Status]bool{
		funding.Identical: true,
		funding.Differs:   true,
		funding.Archived:  false,
		funding.Fork:      false,
	}
	for status, want := range cases {
		if got := status.Removable(); got != want {
			t.Errorf("%s: expected %v, got %v", status, want, got)
		}
	}
}
