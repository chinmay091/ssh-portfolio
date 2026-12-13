package terminal

import "github.com/charmbracelet/lipgloss"

// styles are the terminal visual elements, built once per session from
// a renderer bound to that session (so colors adapt to the client's
// terminal capabilities).
type styles struct {
	title    lipgloss.Style // visitor name
	subtitle lipgloss.Style // role line
	location lipgloss.Style
	body     lipgloss.Style
	dim      lipgloss.Style
	heading  lipgloss.Style // section heading
	item     lipgloss.Style // normal list item
	cursor   lipgloss.Style // selected list item
	link     lipgloss.Style // clickable URL
	label    lipgloss.Style // field label (e.g. "Dates")
	footer   lipgloss.Style // key hints
	box      lipgloss.Style // framed box
	value    lipgloss.Style // emphasis value
}

// Palette (minimal, developer-oriented, high contrast on dark & light).
const (
	cCyan  = "#56B6C2" // headings, name
	cGreen = "#70BF5B" // cursor, positive
	cAmber = "#E29867" // links, accents
	cGray  = "#888888" // secondary text
)

// newStyles builds the style set from a session-bound renderer.
func newStyles(r *lipgloss.Renderer) *styles {
	return &styles{
		title:    r.NewStyle().Bold(true).Foreground(lipgloss.Color(cCyan)),
		subtitle: r.NewStyle().Bold(true),
		location: r.NewStyle().Foreground(lipgloss.Color(cGray)),
		body:     r.NewStyle(),
		dim:      r.NewStyle().Foreground(lipgloss.Color(cGray)),
		heading:  r.NewStyle().Bold(true).Foreground(lipgloss.Color(cCyan)),
		item:     r.NewStyle(),
		cursor:   r.NewStyle().Bold(true).Foreground(lipgloss.Color(cGreen)),
		link:     r.NewStyle().Foreground(lipgloss.Color(cAmber)).Underline(true),
		label:    r.NewStyle().Bold(true),
		footer:   r.NewStyle().Foreground(lipgloss.Color(cGray)).Italic(true),
		box:      r.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(cCyan)).Padding(0, 1),
		value:    r.NewStyle().Bold(true),
	}
}
