package main

import (
	"bytes"
	"go/parser"
	"go/token"
	"regexp"
	"strings"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/cli"
)

// TestPackageDoc_documentsEveryCommandAndFlag keeps the pkg.go.dev page in
// sync with the CLI: it reads each command's -h output.
func TestPackageDoc_documentsEveryCommandAndFlag(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "doc.go", nil, parser.ParseComments|parser.PackageClauseOnly)
	if err != nil {
		t.Fatal(err)
	}
	doc := file.Doc.Text()
	flagLine := regexp.MustCompile(`(?m)^\s+(?:-[a-z], )?--([a-z-]+)`)
	for _, command := range []string{"validate", "list", "remove", "apply", "completion", "version", "help"} {
		if !strings.Contains(doc, "github-funding "+command) {
			t.Errorf("doc.go misses an example of %q", command)
		}
		var help bytes.Buffer
		cli.Run([]string{command, "-h"}, cli.Env{Stdout: &help, Stderr: &help})
		for _, match := range flagLine.FindAllStringSubmatch(help.String(), -1) {
			if match[1] != "help" && !strings.Contains(doc, "--"+match[1]) {
				t.Errorf("doc.go misses %s --%s", command, match[1])
			}
		}
	}
}
