package cli

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/edouard-lopez/github-funding/internal/health"
	"github.com/edouard-lopez/github-funding/internal/plan"
	"github.com/edouard-lopez/github-funding/internal/scan"
)

// source is a file or URL to publish at target in the .github repository.
type source struct {
	target string
	from   string
}

// sources collects, in command-line order, the files apply publishes.
type sources []source

// add records from for target; a single file flag given twice keeps the last.
func (s *sources) add(target, from string) {
	for i := range *s {
		if (*s)[i].target == target {
			(*s)[i].from = from
			return
		}
	}
	*s = append(*s, source{target: target, from: from})
}

// addHealthFlags defines --funding and one flag per community health file.
func addHealthFlags(flags *flag.FlagSet) *sources {
	s := &sources{}
	flags.Func("funding", "`FILE|URL` to publish as "+scan.GlobalPath, func(from string) error {
		s.add(scan.GlobalPath, from)
		return nil
	})
	for _, kind := range health.Kinds {
		usage := "`FILE|URL` to publish as " + kind.Path
		if kind.Repeatable() {
			usage = "`FILE|URL` to publish in " + kind.Path + " (repeatable)"
		}
		flags.Func(kind.Flag, usage, func(from string) error {
			s.add(kind.Target(from), from)
			return nil
		})
	}
	return s
}

// read fetches every source and validates the FUNDING.yml.
func (s sources) read() ([]plan.File, error) {
	files := make([]plan.File, 0, len(s))
	for _, src := range s {
		content, err := readSource(src.from)
		if err != nil {
			return nil, err
		}
		if src.target == scan.GlobalPath {
			if err := validateFunding(src.from, content); err != nil {
				return nil, err
			}
		}
		files = append(files, plan.File{Path: src.target, Content: content})
	}
	return files, nil
}

var httpClient = &http.Client{Timeout: 30 * time.Second}

// readSource reads an http(s) URL, or a local file otherwise.
func readSource(from string) ([]byte, error) {
	parsed, err := url.Parse(from)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return os.ReadFile(from)
	}
	response, err := httpClient.Get(from)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get %s: %s", from, response.Status)
	}
	return io.ReadAll(response.Body)
}
