package cli

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/spf13/pflag"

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
func addHealthFlags(flags *pflag.FlagSet) *sources {
	s := &sources{}
	flags.Var(&argValue{typ: "FILE|URL", onSet: func(from string) {
		s.add(scan.GlobalPath, from)
	}}, "funding", "publish as "+scan.GlobalPath)
	for _, kind := range health.Kinds {
		usage := "publish as " + kind.Path
		if kind.Repeatable() {
			usage = "publish in " + kind.Path + " (repeatable)"
		}
		flags.Var(&argValue{typ: "FILE|URL", onSet: func(from string) {
			s.add(kind.Target(from), from)
		}}, kind.Flag, usage)
	}
	return s
}

// argValue is a flag value whose type, such as FILE|URL, names it in help;
// unlike a backquoted name in the usage, it keeps completion descriptions clean.
type argValue struct {
	typ   string
	value string
	onSet func(string)
}

func (v *argValue) String() string { return v.value }

func (v *argValue) Type() string { return v.typ }

func (v *argValue) Set(value string) error {
	v.value = value
	if v.onSet != nil {
		v.onSet(value)
	}
	return nil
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
