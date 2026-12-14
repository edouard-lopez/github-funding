// Package report prints a scan result as a table with status icons.
package report

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/edouard-lopez/github-funding/internal/ansi"
	"github.com/edouard-lopez/github-funding/internal/funding"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

// Options tune the output.
type Options struct {
	Color    bool // wrap statuses in ANSI colors
	ShowDiff bool // print a diff under each differing file
}

type label struct {
	color string
	text  string
}

var statusLabels = map[funding.Status]label{
	funding.Identical: {color: ansi.Green, text: "✔ identical · safe to remove"},
	funding.Archived:  {color: ansi.Yellow, text: "📦 archived · skipped"},
	funding.Fork:      {color: ansi.Cyan, text: "🔀 fork · skipped (use --forks)"},
}

var globalLabels = map[scan.GlobalState]label{
	scan.GlobalPresent:   {color: ansi.Green, text: "✔ public · FUNDING.yml present"},
	scan.GlobalMissing:   {color: ansi.Yellow, text: "➕ missing · apply will create it"},
	scan.GlobalNoFunding: {color: ansi.Yellow, text: "📝 no FUNDING.yml · apply will add it"},
	scan.GlobalPrivate:   {color: ansi.Red, text: "🔒 private · GitHub ignores it, make it public"},
}

// Render writes the scan result to out.
func Render(out io.Writer, result scan.Result, opts Options) {
	fmt.Fprintf(out, "Global  %s/%s\n  %s\n\n", result.Owner, scan.GlobalRepo, paint(globalLabels[result.Global], opts))
	renderRows(out, result.Rows, opts)
	fmt.Fprintf(out, "\n%s\n", summary(result.Rows))
	renderSponsorshipsOff(out, result, opts)
}

// renderSponsorshipsOff warns about repositories where GitHub hides the
// Sponsor button whatever their FUNDING.yml says.
func renderSponsorshipsOff(out io.Writer, result scan.Result, opts Options) {
	if len(result.SponsorshipsOff) == 0 {
		return
	}
	warning := label{color: ansi.Yellow, text: fmt.Sprintf("🙈 Sponsor button off in %d repositories: %s",
		len(result.SponsorshipsOff), strings.Join(result.SponsorshipsOff, ", "))}
	fmt.Fprintf(out, "\n%s\n  run: github-funding apply %s --enable-sponsorships --all\n", paint(warning, opts), result.Owner)
}

func renderRows(out io.Writer, rows []scan.Row, opts Options) {
	if len(rows) == 0 {
		fmt.Fprintln(out, "No repository has its own FUNDING.yml: the global one applies everywhere.")
		return
	}
	table := tabwriter.NewWriter(out, 0, 0, 3, ' ', 0)
	fmt.Fprintln(table, "REPO\tFILE\tSTATUS")
	for _, row := range rows {
		fmt.Fprintf(table, "%s\t%s\t%s\n", row.File.Repo, row.File.Path, paint(rowLabel(row), opts))
		if opts.ShowDiff && row.Status == funding.Differs {
			table.Flush()
			renderDiff(out, row.Diff, opts)
		}
	}
	table.Flush()
}

func rowLabel(row scan.Row) label {
	l := statusLabels[row.Status]
	if row.Status == funding.Differs {
		l = label{color: ansi.Yellow, text: fmt.Sprintf("⚠️ differs · %d lines", row.Diff.Changed)}
	}
	if row.File.Fork && row.Status != funding.Fork {
		l.text = "🔀 fork · " + l.text // few forks have commits that justify donations
	}
	return l
}

func paint(l label, opts Options) string {
	return ansi.Painter{Enabled: opts.Color}.Paint(l.color, l.text)
}

func summary(rows []scan.Row) string {
	counts := map[funding.Status]int{}
	for _, row := range rows {
		counts[row.Status]++
	}
	return fmt.Sprintf("%d ✔ identical · %d ⚠️ differ · %d 📦 archived · %d 🔀 fork",
		counts[funding.Identical], counts[funding.Differs], counts[funding.Archived], counts[funding.Fork])
}

// diffColors highlights what removing a repository file changes:
// red for the lines it loses, green for the lines the global file brings.
var diffColors = map[byte]string{'-': ansi.Red, '+': ansi.Green}

func renderDiff(out io.Writer, diff funding.LineDiff, opts Options) {
	for line := range strings.Lines(diff.Text) {
		fmt.Fprintln(out, "    "+paint(diffLabel(strings.TrimSuffix(line, "\n")), opts))
	}
}

func diffLabel(line string) label {
	if line == "" {
		return label{text: line}
	}
	return label{color: diffColors[line[0]], text: line}
}
