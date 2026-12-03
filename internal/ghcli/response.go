package ghcli

import (
	"bytes"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// HTTPError is a GitHub API answer with an error status.
type HTTPError struct {
	Status int
	Err    error // what gh reported
}

func (e *HTTPError) Error() string { return fmt.Sprintf("HTTP %d: %v", e.Status, e.Err) }

func (e *HTTPError) Unwrap() error { return e.Err }

// decodeResponse splits the output of `gh api --include` into its status
// and body. runErr is returned as is when gh failed before any HTTP answer.
func decodeResponse(out []byte, runErr error) ([]byte, error) {
	status, body, ok := splitResponse(out)
	switch {
	case !ok:
		return nil, runErr
	case status >= http.StatusBadRequest:
		return nil, &HTTPError{Status: status, Err: runErr}
	default:
		return body, nil
	}
}

// splitResponse parses "HTTP/2.0 404 Not Found\n", the headers up to an
// empty line, then the body.
func splitResponse(out []byte) (status int, body []byte, ok bool) {
	statusLine, rest, _ := bytes.Cut(out, []byte("\n"))
	fields := strings.Fields(string(statusLine))
	if len(fields) < 2 || !strings.HasPrefix(fields[0], "HTTP/") {
		return 0, nil, false
	}
	status, err := strconv.Atoi(fields[1])
	if err != nil {
		return 0, nil, false
	}
	for len(rest) > 0 {
		var line []byte
		line, rest, _ = bytes.Cut(rest, []byte("\n"))
		if len(bytes.TrimRight(line, "\r")) == 0 {
			break
		}
	}
	return status, rest, true
}
