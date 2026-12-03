package ghcli

import (
	"errors"
	"testing"
)

func response(status, body string) []byte {
	return []byte("HTTP/2.0 " + status + "\nContent-Type: application/json\r\n\r\n" + body)
}

func TestDecodeResponse_successReturnsTheBody(t *testing.T) {
	body, err := decodeResponse(response("200 OK", "cli\n"), nil)
	if err != nil || string(body) != "cli\n" {
		t.Fatalf("expected the body, got %q err=%v", body, err)
	}
}

func TestDecodeResponse_errorStatusIsTyped(t *testing.T) {
	cases := map[string]struct {
		status   string
		notFound bool
	}{
		"not found":    {"404 Not Found", true},
		"server error": {"500 Internal Server Error", false},
		"forbidden":    {"403 Forbidden", false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := decodeResponse(response(tc.status, `{"message":"x"}`), errors.New("gh: exit status 1"))
			var httpErr *HTTPError
			if !errors.As(err, &httpErr) {
				t.Fatalf("expected an *HTTPError, got %v", err)
			}
			if isNotFound(err) != tc.notFound {
				t.Fatalf("isNotFound: expected %v for %v", tc.notFound, err)
			}
		})
	}
}

func TestDecodeResponse_failureBeforeAnyRequestKeepsTheError(t *testing.T) {
	failure := errors.New("gh: not logged in")
	if _, err := decodeResponse(nil, failure); !errors.Is(err, failure) || isNotFound(err) {
		t.Fatalf("expected the original error, got %v", err)
	}
}

func TestIsNotFound_ignoresErrorWording(t *testing.T) {
	if isNotFound(errors.New("HTTP 404")) {
		t.Fatal("a 404 must be read from the status, not from the error text")
	}
}
