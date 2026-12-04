// Package health lists the default community health files GitHub reads
// from an owner's public .github repository, besides FUNDING.yml.
//
// See https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file
package health

import (
	"net/url"
	"path"
	"strings"
)

// Kind is a type of default community health file.
type Kind struct {
	Flag string // the apply flag that publishes it
	Path string // where it goes in the .github repository; a folder ends with "/"
}

// Kinds lists every default community health file but FUNDING.yml.
// GitHub reads .github/ before the root and docs/, so files go there.
var Kinds = []Kind{
	{Flag: "accessibility", Path: ".github/ACCESSIBILITY.md"},
	{Flag: "code-of-conduct", Path: ".github/CODE_OF_CONDUCT.md"},
	{Flag: "contributing", Path: ".github/CONTRIBUTING.md"},
	{Flag: "security", Path: ".github/SECURITY.md"},
	{Flag: "support", Path: ".github/SUPPORT.md"},
	{Flag: "vulnerability-report", Path: ".github/VULNERABILITY_REPORT.yml"},
	{Flag: "pull-request-template", Path: ".github/pull_request_template.md"},
	{Flag: "issue-template", Path: ".github/ISSUE_TEMPLATE/"},
	{Flag: "discussion-template", Path: ".github/DISCUSSION_TEMPLATE/"},
}

// Repeatable tells whether the kind is a folder that takes several files.
func (k Kind) Repeatable() bool {
	return strings.HasSuffix(k.Path, "/")
}

// Target is where source, a file path or URL, goes in the .github repository:
// the kind's path, or its folder followed by the source's file name.
func (k Kind) Target(source string) string {
	if !k.Repeatable() {
		return k.Path
	}
	return k.Path + fileName(source)
}

func fileName(source string) string {
	if parsed, err := url.Parse(source); err == nil && parsed.Scheme != "" {
		return path.Base(parsed.Path)
	}
	return path.Base(source)
}
