// Package plan turns a scan into GitHub changes, previews them,
// and applies them only when asked.
package plan

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"

	"github.com/edouard-lopez/github-funding/internal/ansi"
	"github.com/edouard-lopez/github-funding/internal/funding"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

// Branch is the branch every pull request of this tool uses.
const Branch = "chore/global-funding-yml"

const healthDocs = "https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file"

// ErrNothingSelected means remove got neither repositories nor --all.
var ErrNothingSelected = errors.New("select repositories to clean, or pass --all")

// Kind is the type of a GitHub change.
type Kind string

// Kinds of GitHub changes.
const (
	CreateRepo    Kind = "create repository" // create the owner's public .github repository
	ProposeChange Kind = "propose change"    // open a pull request that adds, updates or deletes a file
	// EnableSponsorships and DisableSponsorships turn a repository's
	// Sponsorships setting on or off. A setting has no file, so it changes
	// directly, without a pull request.
	EnableSponsorships  Kind = "enable sponsorships"
	DisableSponsorships Kind = "disable sponsorships"
)

// Change is a one-file pull request. A nil Content deletes the file.
type Change struct {
	Path    string
	Content []byte
	Title   string
	Body    string
}

// Action is one step of a plan.
type Action struct {
	Kind   Kind
	Owner  string
	Repo   string
	Change Change
}

// Changer performs actions on GitHub.
type Changer interface {
	CreatePublicRepo(owner, name string) error
	ProposeChange(owner, repo string, change Change) (prURL string, err error)
	SetSponsorships(owner, repo string, enabled bool) error
}

// Selection picks which repository files remove targets.
type Selection struct {
	Repos []string
	All   bool
}

// Removals plans one pull request per FUNDING.yml to delete.
// Archived repositories and skipped forks are never targeted.
func Removals(result scan.Result, selection Selection) ([]Action, error) {
	if !selection.All && len(selection.Repos) == 0 {
		return nil, ErrNothingSelected
	}
	removable := removableRows(result.Rows)
	if selection.All {
		return removalActions(result.Owner, removable), nil
	}
	chosen, err := pick(removable, selection.Repos)
	if err != nil {
		return nil, err
	}
	return removalActions(result.Owner, chosen), nil
}

func removableRows(rows []scan.Row) []scan.Row {
	var removable []scan.Row
	for _, row := range rows {
		if row.Status.Removable() {
			removable = append(removable, row)
		}
	}
	return removable
}

func pick(rows []scan.Row, repos []string) ([]scan.Row, error) {
	var chosen []scan.Row
	for _, repo := range repos {
		matched := false
		for _, row := range rows {
			if row.File.Repo == repo {
				chosen = append(chosen, row)
				matched = true
			}
		}
		if !matched {
			return nil, fmt.Errorf("%s has no removable FUNDING.yml (absent, archived or fork)", repo)
		}
	}
	return chosen, nil
}

func removalActions(owner string, rows []scan.Row) []Action {
	actions := make([]Action, 0, len(rows))
	for _, row := range rows {
		actions = append(actions, Action{
			Kind: ProposeChange, Owner: owner, Repo: row.File.Repo,
			Change: Change{
				Path:  row.File.Path,
				Title: "chore: use the global FUNDING.yml",
				Body: fmt.Sprintf("Remove `%s` so the global FUNDING.yml from [%s/.github](https://github.com/%s/.github) applies.",
					row.File.Path, owner, owner),
			},
		})
	}
	return actions
}

// File is a file to publish in the owner's .github repository.
type File struct {
	Path    string // in the .github repository
	Content []byte // what to publish
	Current []byte // what the repository has, nil when absent
}

// upToDate tells whether the repository already has the file. FUNDING.yml
// compares by platforms and values; other files byte for byte.
func (f File) upToDate() bool {
	if f.Current == nil {
		return false
	}
	if f.Path == scan.GlobalPath {
		return funding.Equivalent(f.Content, f.Current)
	}
	return bytes.Equal(f.Content, f.Current)
}

// Apply plans the changes that publish files in the owner's .github repository.
func Apply(owner string, state scan.GlobalState, files []File) ([]Action, error) {
	var actions []Action
	switch state {
	case scan.GlobalPrivate:
		return nil, fmt.Errorf(
			"%s/%s is private, and GitHub ignores a private .github repository: make it public first",
			owner, scan.GlobalRepo,
		)
	case scan.GlobalMissing:
		actions = append(actions, Action{Kind: CreateRepo, Owner: owner, Repo: scan.GlobalRepo})
	}
	changed := slices.DeleteFunc(slices.Clone(files), File.upToDate)
	for _, file := range changed {
		actions = append(actions, publish(owner, file, names(changed)))
	}
	return actions, nil
}

// publish proposes one file. The files of a run share one pull request,
// so each change carries the title and body naming them all.
func publish(owner string, file File, names string) Action {
	return Action{
		Kind: ProposeChange, Owner: owner, Repo: scan.GlobalRepo,
		Change: Change{
			Path: file.Path, Content: file.Content,
			Title: "chore: set the default " + names,
			Body: fmt.Sprintf("GitHub uses the default %s in every repository of %s without its own. "+
				"See [default community health files](%s).", names, owner, healthDocs),
		},
	}
}

func names(files []File) string {
	names := make([]string, len(files))
	for i, file := range files {
		names[i] = path.Base(file.Path)
	}
	return strings.Join(names, ", ")
}

// Output is where a plan prints, and how it colors repository names.
type Output struct {
	io.Writer
	ansi.Painter
}

// Preview describes the actions without changing GitHub.
func Preview(actions []Action, out Output) {
	if reportNothingToDo(actions, out) {
		return
	}
	for _, action := range actions {
		fmt.Fprintln(out, "[dry-run] would", describe(action, out.Painter))
	}
	fmt.Fprintln(out, "Run again with --yes to apply.")
}

// Run applies the actions in order and stops at the first failure.
func Run(changer Changer, actions []Action, out Output) error {
	if reportNothingToDo(actions, out) {
		return nil
	}
	for _, action := range actions {
		if err := apply(changer, action, out); err != nil {
			return fmt.Errorf("%s: %w", describe(action, ansi.Painter{}), err)
		}
	}
	return nil
}

func reportNothingToDo(actions []Action, out io.Writer) bool {
	if len(actions) > 0 {
		return false
	}
	fmt.Fprintln(out, "✔ nothing to do")
	return true
}

func apply(changer Changer, action Action, out Output) error {
	switch action.Kind {
	case CreateRepo:
		if err := changer.CreatePublicRepo(action.Owner, action.Repo); err != nil {
			return err
		}
		fmt.Fprintln(out, "✔ created", target(action, out.Painter))
	case ProposeChange:
		url, err := changer.ProposeChange(action.Owner, action.Repo, action.Change)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "✔ opened PR on %s: %s\n", target(action, out.Painter), url)
	case EnableSponsorships, DisableSponsorships:
		enabled := action.Kind == EnableSponsorships
		if err := changer.SetSponsorships(action.Owner, action.Repo, enabled); err != nil {
			return err
		}
		fmt.Fprintf(out, "✔ turned %s the Sponsor button of %s\n", onOff(enabled), target(action, out.Painter))
	}
	return nil
}

func describe(action Action, painter ansi.Painter) string {
	switch {
	case action.Kind == CreateRepo:
		return "create public repository " + target(action, painter)
	case action.Kind == EnableSponsorships:
		return "turn on the Sponsor button of " + target(action, painter)
	case action.Kind == DisableSponsorships:
		return "turn off the Sponsor button of " + target(action, painter)
	case action.removes():
		return fmt.Sprintf("open PR on %s deleting %s", target(action, painter), action.Change.Path)
	default:
		return fmt.Sprintf("open PR on %s writing %s", target(action, painter), action.Change.Path)
	}
}

// target names the action's repository: red when the action removes a file,
// green when it creates or writes one.
func target(action Action, painter ansi.Painter) string {
	color := ansi.Green
	if action.removes() {
		color = ansi.Red
	}
	return painter.Paint(color, action.Owner+"/"+action.Repo)
}

// removes tells whether the action deletes a file.
func (a Action) removes() bool {
	return a.Kind == ProposeChange && a.Change.Content == nil
}
