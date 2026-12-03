package spinner_test

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/edouard-lopez/github-funding/internal/spinner"
)

// syncBuffer is a bytes.Buffer safe for the spinner goroutine and the test.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestStart_animatesTheMessageUntilStopped(t *testing.T) {
	var out syncBuffer

	stop := spinner.Start(&out, "Scanning me")
	time.Sleep(250 * time.Millisecond)
	stop()

	got := out.String()
	for _, want := range []string{"\r⠋ Scanning me", "\r⠙ Scanning me", "\r⠹ Scanning me"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing frame %q in %q", want, got)
		}
	}
	if !strings.HasSuffix(got, "\r\x1b[K") {
		t.Errorf("stop must clear the line, got %q", got)
	}
}

func TestStart_stopEndsTheAnimation(t *testing.T) {
	var out syncBuffer
	stop := spinner.Start(&out, "Scanning me")

	stop()
	written := out.String()
	time.Sleep(150 * time.Millisecond)
	stop() // a second stop is harmless

	if out.String() != written {
		t.Fatalf("the spinner wrote after stop: %q", strings.TrimPrefix(out.String(), written))
	}
}

func TestElapsed(t *testing.T) {
	cases := map[time.Duration]string{
		340 * time.Millisecond:                "0.3s",
		12*time.Second + 460*time.Millisecond: "12.5s",
		70*time.Second + 20*time.Millisecond:  "1m10s",
	}
	for duration, want := range cases {
		if got := spinner.Elapsed(duration); got != want {
			t.Errorf("Elapsed(%v): expected %q, got %q", duration, want, got)
		}
	}
}
