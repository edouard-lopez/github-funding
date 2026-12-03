// Package funding validates and compares GitHub FUNDING.yml files.
package funding

import (
	"errors"
	"fmt"
	"net/url"
	"sort"

	"gopkg.in/yaml.v3"
)

const maxListEntries = 4

// listKeys accept a single value or a list of up to maxListEntries values.
var listKeys = map[string]bool{"github": true, "custom": true}

// singleKeys accept exactly one value.
// lfx_crowdfunding is kept because GitHub's own template still ships it.
var singleKeys = map[string]bool{
	"patreon": true, "open_collective": true, "ko_fi": true, "tidelift": true,
	"community_bridge": true, "liberapay": true, "issuehunt": true,
	"lfx_crowdfunding": true, "polar": true, "buy_me_a_coffee": true, "thanks_dev": true,
}

// Validate returns every problem found in a FUNDING.yml content.
// An empty result means the file is valid.
func Validate(content []byte) []error {
	var root yaml.Node
	if err := yaml.Unmarshal(content, &root); err != nil {
		return []error{fmt.Errorf("invalid YAML: %w", err)}
	}
	if isEmptyDocument(root) {
		return []error{errors.New("no funding platform set")}
	}
	mapping := root.Content[0]
	if mapping.Kind != yaml.MappingNode {
		return []error{errors.New("FUNDING.yml must be a mapping of platform: value")}
	}
	return validateMapping(mapping)
}

func isEmptyDocument(root yaml.Node) bool {
	return len(root.Content) == 0
}

func validateMapping(mapping *yaml.Node) []error {
	var errs []error
	platformsSet := 0
	for i := 0; i < len(mapping.Content); i += 2 {
		key, value := mapping.Content[i].Value, mapping.Content[i+1]
		values, err := scalarValues(key, value)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		errs = append(errs, validateEntry(key, values)...)
		if len(values) > 0 {
			platformsSet++
		}
	}
	if platformsSet == 0 && len(errs) == 0 {
		errs = append(errs, errors.New("no funding platform set"))
	}
	return errs
}

func scalarValues(key string, node *yaml.Node) ([]string, error) {
	switch node.Kind {
	case yaml.ScalarNode:
		if node.Value == "" {
			return nil, nil
		}
		return []string{node.Value}, nil
	case yaml.SequenceNode:
		values := make([]string, 0, len(node.Content))
		for _, item := range node.Content {
			values = append(values, item.Value)
		}
		return values, nil
	default:
		return nil, fmt.Errorf("%q must be a string or a list of strings", key)
	}
}

func validateEntry(key string, values []string) []error {
	switch {
	case listKeys[key]:
		return validateListEntry(key, values)
	case singleKeys[key]:
		if len(values) > 1 {
			return []error{fmt.Errorf("%q accepts a single value, got %d", key, len(values))}
		}
		return nil
	default:
		return []error{fmt.Errorf("unknown key %q (known keys: %v)", key, KnownKeys())}
	}
}

func validateListEntry(key string, values []string) []error {
	var errs []error
	if len(values) > maxListEntries {
		errs = append(errs, fmt.Errorf("%q accepts at most %d values, got %d", key, maxListEntries, len(values)))
	}
	if key == "custom" {
		for _, value := range values {
			if !isHTTPURL(value) {
				errs = append(errs, fmt.Errorf("%q value %q is not an http(s) URL", key, value))
			}
		}
	}
	return errs
}

func isHTTPURL(value string) bool {
	parsed, err := url.Parse(value)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

// KnownKeys lists every platform key that FUNDING.yml accepts, sorted.
func KnownKeys() []string {
	keys := make([]string, 0, len(listKeys)+len(singleKeys))
	for key := range listKeys {
		keys = append(keys, key)
	}
	for key := range singleKeys {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
