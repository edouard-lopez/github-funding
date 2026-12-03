package funding

import (
	"reflect"

	"gopkg.in/yaml.v3"
)

// Status tells how a repository's FUNDING.yml relates to the global one.
type Status int

const (
	Identical Status = iota // same platforms and values: safe to remove
	Differs                 // other platforms or values: review before removing
	Archived                // read-only repository: skipped
	Fork                    // fork: skipped unless --forks is set
)

func (s Status) String() string {
	return [...]string{"identical", "differs", "archived", "fork"}[s]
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
// Comments, key order, empty keys and scalar-vs-list forms are ignored.
func Classify(global []byte, repo RepoFile) Status {
	switch {
	case repo.Archived:
		return Archived
	case repo.Fork:
		return Fork
	case sameFunding(global, repo.Content):
		return Identical
	default:
		return Differs
	}
}

func sameFunding(a, b []byte) bool {
	left, errLeft := normalize(a)
	right, errRight := normalize(b)
	return errLeft == nil && errRight == nil && reflect.DeepEqual(left, right)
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
