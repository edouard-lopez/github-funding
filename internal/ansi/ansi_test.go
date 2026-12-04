package ansi_test

import (
	"testing"

	"github.com/edouard-lopez/github-funding/internal/ansi"
)

func TestPainter_Paint(t *testing.T) {
	cases := map[string]struct {
		painter ansi.Painter
		color   string
		want    string
	}{
		"enabled wraps the text":  {ansi.Painter{Enabled: true}, ansi.Red, "\x1b[31mme/other\x1b[0m"},
		"disabled keeps it plain": {ansi.Painter{}, ansi.Red, "me/other"},
		"no color keeps it plain": {ansi.Painter{Enabled: true}, "", "me/other"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := tc.painter.Paint(tc.color, "me/other"); got != tc.want {
				t.Fatalf("expected %q, got %q", tc.want, got)
			}
		})
	}
}
