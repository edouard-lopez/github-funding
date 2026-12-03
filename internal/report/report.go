// Package report prints a scan result as a table with status icons.
package report

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/edouard-lopez/github-funding/internal/funding"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

// ANSI color codes.
const (
	Green  = "\x1b[32m"
	Yellow = "\x1b[33m"
	Cyan   = "\x1b[36m"
	Red    = "\x1b[31m"
	reset  = "\x1b[0m"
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
	funding.Identical: {Green, "✔ identical · safe to remove"},
	funding.Archived:  {Yellow, "📦 archived · skipped"},
	funding.Fork:      {Cyan, "🔀 fork · skipped (use --forks)"},
}

var globalLabels = map[scan.GlobalState]label{
	scan.GlobalPresent:   {Green, "✔ public · FUNDING.yml present"},
	scan.GlobalMissing:   {Yellow, "➕ missing · apply will create it"},
	scan.GlobalNoFunding: {Yellow, "📝 no FUNDING.yml · apply will add it"},
	scan.GlobalPrivate:   {Red, "🔒 private · GitHub ignores it, make it public"},
}

// Render writes the scan result to out.
func Render(out io.Writer, result scan.Result, opts Options) {
	fmt.Fprintf(out, "Global  %s/%s\n  %s\n\n", result.Owner, scan.GlobalRepo, paint(globalLabels[result.Global], opts))
	renderRows(out, result.Rows, opts)
	fmt.Fprintf(out, "\n%s\n", summary(result.Rows))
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
			fmt.Fprint(out, indent(row.Diff.Text, "    "))
		}
	}
	table.Flush()
}

func rowLabel(row scan.Row) label {
	l := statusLabels[row.Status]
	if row.Status == funding.Differs {
		l = label{Yellow, fmt.Sprintf("⚠️ differs · %d lines", row.Diff.Changed)}
	}
	if row.File.Fork && row.Status != funding.Fork {
		l.text = "🔀 fork · " + l.text // few forks have commits that justify donations
	}
	return l
}

func paint(l label, opts Options) string {
	if !opts.Color {
		return l.text
	}
	return l.color + l.text + reset
}

func summary(rows []scan.Row) string {
	counts := map[funding.Status]int{}
	for _, row := range rows {
		counts[row.Status]++
	}
	return fmt.Sprintf("%d ✔ identical · %d ⚠️ differ · %d 📦 archived · %d 🔀 fork",
		counts[funding.Identical], counts[funding.Differs], counts[funding.Archived], counts[funding.Fork])
}

func indent(text, prefix string) string {
	lines := strings.SplitAfter(text, "\n")
	var out strings.Builder
	for _, line := range lines {
		if line != "" {
			out.WriteString(prefix + line)
		}
	}
	return out.String()
}
