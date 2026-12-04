// Package ansi colors text for a terminal.
package ansi

// ANSI color codes.
const (
	Red    = "\x1b[31m"
	Green  = "\x1b[32m"
	Yellow = "\x1b[33m"
	Cyan   = "\x1b[36m"
	reset  = "\x1b[0m"
)

// Painter colors text when Enabled, usually when the output is a terminal.
type Painter struct {
	Enabled bool
}

// Paint wraps text in color, or returns it plain when disabled or color is empty.
func (p Painter) Paint(color, text string) string {
	if !p.Enabled || color == "" {
		return text
	}
	return color + text + reset
}
