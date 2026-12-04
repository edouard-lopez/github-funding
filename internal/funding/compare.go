package funding

import (
	"maps"
	"slices"

	"gopkg.in/yaml.v3"
)

// Status tells how a repository's FUNDING.yml relates to the global one.
type Status string

// Statuses of a repository FUNDING.yml.
const (
	Identical Status = "identical" // same platforms and values: safe to remove
	Differs   Status = "differs"   // other platforms or values: review before removing
	Archived  Status = "archived"  // read-only repository: skipped
	Fork      Status = "fork"      // fork: skipped unless --forks is set
)

// Removable tells whether remove may delete a file with this status.
func (s Status) Removable() bool {
	return s == Identical || s == Differs
}

// RepoFile is a FUNDING.yml found in a repository.
type RepoFile struct {
	Repo     string
	Path     string
	Content  []byte
	Archived bool
	Fork     bool
}

// Classify compares a repository file with the global FUNDING.yml.
func Classify(global []byte, repo RepoFile) Status {
	switch {
	case repo.Archived:
		return Archived
	case repo.Fork:
		return Fork
	case Equivalent(global, repo.Content):
		return Identical
	default:
		return Differs
	}
}

// Equivalent tells whether two FUNDING.yml set the same platforms and values.
// Comments, key order, empty keys and scalar-vs-list forms are ignored.
func Equivalent(a, b []byte) bool {
	left, errLeft := normalize(a)
	right, errRight := normalize(b)
	return errLeft == nil && errRight == nil && maps.EqualFunc(left, right, slices.Equal[[]string])
}

// normalize maps each non-empty platform to its list of values.
func normalize(content []byte) (map[string][]string, error) {
	var raw map[string]any
	if err := yaml.Unmarshal(content, &raw); err != nil {
		return nil, err
	}
	normalized := map[string][]string{}
	for key, value := range raw {
		if values := asStrings(value); len(values) > 0 {
			normalized[key] = values
		}
	}
	return normalized, nil
}

func asStrings(value any) []string {
	switch typed := value.(type) {
	case nil:
		return nil
	case []any:
		values := make([]string, 0, len(typed))
		for _, item := range typed {
			values = append(values, toString(item))
		}
		return values
	default:
		return []string{toString(typed)}
	}
}

func toString(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	out, _ := yaml.Marshal(value)
	return string(out)
}
