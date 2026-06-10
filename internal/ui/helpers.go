package ui

import (
	"fmt"
	"strings"
)

// trimmed is a thin alias for strings.TrimSpace used in form handling.
func trimmed(s string) string { return strings.TrimSpace(s) }

// plural renders "1 unit" / "3 units" given a count and singular noun.
func plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// stars renders a 0-5 rating as filled/empty star glyphs plus the number.
func stars(r float64) string {
	full := int(r + 0.5)
	if full > 5 {
		full = 5
	}
	if full < 0 {
		full = 0
	}
	return strings.Repeat("★", full) + strings.Repeat("☆", 5-full) + fmt.Sprintf(" %.1f", r)
}

// truncate shortens s to max runes, appending an ellipsis when cut.
func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return string(r[:max])
	}
	return string(r[:max-1]) + "…"
}

// pad right-pads s with spaces to the given width (no truncation).
func pad(s string, width int) string {
	if len([]rune(s)) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len([]rune(s)))
}
