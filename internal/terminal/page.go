package terminal

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const (
	defaultWidth = 80
	maxWidth     = 88 // longer lines are hard to read, however wide the window is
	minWidth     = 20 // below this the client sent no usable size
	labelWidth   = 10
)

// Only attributes and the 16 basic colors: they follow the visitor's own
// theme, so the text stays readable on dark and light backgrounds.
const (
	styleHeading = "1;36" // bold cyan
	styleName    = "1"    // bold
	styleKey     = "36"   // cyan: something you can type
	styleDim     = "2"
)

// page builds the text of one command's output.
type page struct {
	b     strings.Builder
	width int
	color bool
}

func newPage(width int, color bool) *page {
	if width < minWidth {
		width = defaultWidth
	}
	return &page{width: min(width, maxWidth), color: color}
}

func (pg *page) style(code, s string) string {
	if !pg.color || code == "" || s == "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func (pg *page) blank() { pg.b.WriteByte('\n') }

func (pg *page) heading(s string) { pg.b.WriteString(pg.style(styleHeading, s) + "\n") }

// text writes s wrapped to the page width. The first line starts with
// prefix; the following lines are indented to match it.
func (pg *page) text(prefix, prefixStyle, s, style string) {
	w := ansi.StringWidth(prefix)
	for i, line := range wrap(s, pg.width-w) {
		if i == 0 {
			pg.b.WriteString(pg.style(prefixStyle, prefix))
		} else {
			pg.b.WriteString(strings.Repeat(" ", w))
		}
		pg.b.WriteString(pg.style(style, line) + "\n")
	}
}

func (pg *page) para(s string)   { pg.text("", "", s, "") }
func (pg *page) bullet(s string) { pg.text("  • ", "", s, "") }

// field writes "label   value", or nothing when there is no value.
func (pg *page) field(label, value string) {
	if value != "" {
		pg.text(pad(label, labelWidth), styleDim, value, "")
	}
}

// link is a field that is never wrapped, so that the URL stays in one
// piece for the visitor's terminal to detect or copy.
func (pg *page) link(label, url string) {
	if url != "" {
		pg.b.WriteString(pg.style(styleDim, pad(label, labelWidth)) + url + "\n")
	}
}

func pad(s string, width int) string {
	return s + strings.Repeat(" ", max(1, width-ansi.StringWidth(s)))
}
