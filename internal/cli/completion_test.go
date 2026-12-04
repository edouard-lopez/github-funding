package cli_test

import (
	"strings"
	"testing"
)

func TestCompletion_printsAScriptPerShell(t *testing.T) {
	for shell, want := range map[string]string{
		"bash": "__start_github-funding",
		"zsh":  "#compdef github-funding",
		"fish": "complete -c github-funding",
	} {
		code, out, errOut := run(t, nil, "completion", shell)
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("completion %s: expected %q, got code=%d err=%q", shell, want, code, errOut)
		}
	}
}

func TestCompletion_suggestsCommandsAndFlags(t *testing.T) {
	cases := map[string]struct {
		args  []string
		wants []string
	}{
		"commands":     {[]string{"__complete", ""}, []string{"validate", "list", "remove", "apply", "version", "completion"}},
		"apply flags":  {[]string{"__complete", "apply", "me", "--"}, []string{"--funding", "--security", "--issue-template", "--yes"}},
		"list flags":   {[]string{"__complete", "list", "me", "--"}, []string{"--funding", "--diff", "--forks", "--no-color"}},
		"remove flags": {[]string{"__complete", "remove", "me", "--"}, []string{"--funding", "--all", "--forks", "--no-color", "--yes"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, out, _ := run(t, nil, tc.args...)
			if strings.Contains(out, "`") {
				t.Errorf("descriptions must not show help's backquotes:\n%s", out)
			}
			for _, want := range tc.wants {
				if !strings.Contains(out, want+"\t") && !strings.Contains(out, want+"\n") {
					t.Errorf("missing %q in:\n%s", want, out)
				}
			}
		})
	}
}
