package funding_test

import (
	"strings"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/funding"
)

func TestValidate_acceptsEveryKnownPlatform(t *testing.T) {
	content := `
github: [octocat, hubot]
patreon: octocat
open_collective: octocat
ko_fi:
tidelift:
community_bridge:
liberapay: octocat
issuehunt:
polar:
buy_me_a_coffee: octocat
thanks_dev:
custom: ['https://example.org/donate']
`
	if errs := funding.Validate([]byte(content)); len(errs) != 0 {
		t.Fatalf("expected no error, got %v", errs)
	}
}

func TestValidate_rejects(t *testing.T) {
	cases := map[string]struct {
		content string
		want    string
	}{
		"invalid yaml":         {"github: [unclosed", "invalid YAML"},
		"not a mapping":        {"- github", "must be a mapping"},
		"unknown key":          {"gihub: me", `unknown key "gihub"`},
		"duplicate key":        {"github: a\ngithub: b", `duplicate key "github" on line 2`},
		"obsolete lfx key":     {"github: me\nlfx_crowdfunding: x", `unknown key "lfx_crowdfunding"`},
		"too many github":      {"github: [a, b, c, d, e]", `"github" accepts at most 4`},
		"too many custom":      {"custom: [https://a, https://b, https://c, https://d, https://e]", `"custom" accepts at most 4`},
		"list on single key":   {"patreon: [a, b]", `"patreon" accepts a single value`},
		"custom not a url":     {"custom: [not-a-url]", `"custom" value "not-a-url" is not an http(s) URL`},
		"empty file":           {"", "no funding platform set"},
		"only empty platforms": {"ko_fi:\npolar:", "no funding platform set"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			errs := funding.Validate([]byte(tc.content))
			if !containsError(errs, tc.want) {
				t.Fatalf("expected an error containing %q, got %v", tc.want, errs)
			}
		})
	}
}

func containsError(errs []error, want string) bool {
	for _, err := range errs {
		if strings.Contains(err.Error(), want) {
			return true
		}
	}
	return false
}
