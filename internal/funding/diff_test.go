package funding_test

import (
	"testing"

	"github.com/edouard-lopez/github-funding/internal/funding"
)

func TestDiff(t *testing.T) {
	global := []byte("github: me\nko_fi: me\ncustom: [https://a]\n")
	repo := []byte("github: me\npatreon: me\ncustom: [https://a]\n")

	diff := funding.Diff(global, repo)

	want := " github: me\n-ko_fi: me\n+patreon: me\n custom: [https://a]\n"
	if diff.Text != want {
		t.Fatalf("unexpected diff text:\n%s\nwant:\n%s", diff.Text, want)
	}
	if diff.Changed != 2 {
		t.Fatalf("expected 2 changed lines, got %d", diff.Changed)
	}
}

func TestDiff_identicalHasNoChange(t *testing.T) {
	content := []byte("github: me\n")
	if diff := funding.Diff(content, content); diff.Changed != 0 {
		t.Fatalf("expected 0 changed lines, got %d", diff.Changed)
	}
}
