package terminal

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// wrapWord wraps a single paragraph to width columns. It breaks at
// spaces first; a word longer than the width is hard-broken. ANSI
// sequences are preserved (measured with ansi.StringWidth) so styled
// output wraps correctly. Empty input yields a single empty line.
func wrap(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{""}
	}

	var lines []string
	var cur strings.Builder
	curW := 0

	flush := func() {
		if cur.Len() > 0 {
			lines = append(lines, cur.String())
			cur.Reset()
			curW = 0
		}
	}

	for _, w := range words {
		ws := ansi.StringWidth(w)
		if curW == 0 {
			// current word alone is too wide: hard-break it in.
			if ws > width {
				flush()
				lines = append(lines, hardBreak(w, width)...)
				continue
			}
			cur.WriteString(w)
			curW = ws
			continue
		}
		if curW+1+ws <= width {
			cur.WriteString(" ")
			cur.WriteString(w)
			curW += 1 + ws
		} else {
			// Start a new line with this word; hard-break only if the
			// word is wider than the full width.
			flush()
			if ws > width {
				lines = append(lines, hardBreak(w, width)...)
			} else {
				cur.WriteString(w)
				curW = ws
			}
		}
	}
	flush()
	return lines
}

// visibleWidth is the display width of s in terminal cells (ANSI
// escape sequences are not counted).
func visibleWidth(s string) int {
	return ansi.StringWidth(s)
}

// hardBreak splits s into chunks of at most width columns, breaking
// words that cannot fit on their own line.
func hardBreak(s string, width int) []string {
	if ansi.StringWidth(s) <= width {
		return []string{s}
	}
	var out []string
	var cur strings.Builder
	curW := 0
	for _, r := range s {
		rw := ansi.StringWidth(string(r))
		if curW+rw > width {
			out = append(out, cur.String())
			cur.Reset()
			curW = 0
		}
		cur.WriteRune(r)
		curW += rw
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}
