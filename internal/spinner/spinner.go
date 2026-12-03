// Package spinner animates a message on a terminal while work runs.
package spinner

import (
	"fmt"
	"io"
	"strconv"
	"sync"
	"time"
)

const (
	interval  = 80 * time.Millisecond
	clearLine = "\r\x1b[K"
)

var frames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Start animates message and the time elapsed on w until stop is called.
// stop clears the line and returns once the animation has ended.
func Start(w io.Writer, message string) (stop func()) {
	done := make(chan struct{})
	ended := make(chan struct{})
	start := time.Now()
	go func() {
		defer close(ended)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for frame := 0; ; frame++ {
			fmt.Fprintf(w, "\r%s %s · %s\x1b[K", frames[frame%len(frames)], message, Elapsed(time.Since(start)))
			select {
			case <-done:
				fmt.Fprint(w, clearLine)
				return
			case <-ticker.C:
			}
		}
	}()
	return sync.OnceFunc(func() {
		close(done)
		<-ended
	})
}

// Elapsed formats a duration for humans: tenths of a second under a minute,
// whole seconds above.
func Elapsed(d time.Duration) string {
	if d < time.Minute {
		return strconv.FormatFloat(d.Seconds(), 'f', 1, 64) + "s"
	}
	return d.Round(time.Second).String()
}
