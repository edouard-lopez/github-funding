package ghcli

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/edouard-lopez/github-funding/internal/scan"
)

// FindFiles reads paths from the default branch of every repository in one
// GraphQL query, and leaves out the absent ones. One query replaces a REST
// call, and a gh process, per file.
func (c Client) FindFiles(owner string, repos, paths []string) ([]scan.File, error) {
	out, err := c.run(filesQuery(owner, repos, paths)...)
	if err != nil {
		return nil, err
	}
	var answer struct {
		Data   map[string]map[string]*struct{ Text *string }
		Errors []struct{ Message string }
	}
	if err := json.Unmarshal(out, &answer); err != nil {
		return nil, fmt.Errorf("decode files of %s: %w", owner, err)
	}
	if len(answer.Errors) > 0 {
		return nil, fmt.Errorf("read files of %s: %s", owner, answer.Errors[0].Message)
	}
	var files []scan.File
	for i, repo := range repos {
		for j, path := range paths {
			if blob := answer.Data[alias("r", i)][alias("f", j)]; blob != nil && blob.Text != nil {
				files = append(files, scan.File{Repo: repo, Path: path, Content: []byte(*blob.Text)})
			}
		}
	}
	return files, nil
}

// filesQuery builds the gh arguments of FindFiles. Names and paths travel as
// variables, never inside the query text, so no file name can alter it.
func filesQuery(owner string, repos, paths []string) []string {
	args := []string{"api", "graphql", "-f", "owner=" + owner}
	variables := []string{"$owner: String!"}
	var blobs strings.Builder
	for j, path := range paths {
		f := alias("f", j)
		args = append(args, "-f", f+"=HEAD:"+path)
		variables = append(variables, "$"+f+": String!")
		fmt.Fprintf(&blobs, "%s: object(expression: $%s) { ... on Blob { text } } ", f, f)
	}
	var fields strings.Builder
	for i, repo := range repos {
		r := alias("r", i)
		args = append(args, "-f", r+"="+repo)
		variables = append(variables, "$"+r+": String!")
		fmt.Fprintf(&fields, "%s: repository(owner: $owner, name: $%s) { %s} ", r, r, blobs.String())
	}
	query := fmt.Sprintf("query(%s) { %s}", strings.Join(variables, ", "), fields.String())
	return append(args, "-f", "query="+query)
}

func alias(prefix string, index int) string {
	return prefix + strconv.Itoa(index)
}
