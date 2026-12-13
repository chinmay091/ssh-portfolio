package terminal

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// hyperlink wraps text in an OSC 8 hyperlink. Terminals that support it
// (most modern ones) make the text clickable; others ignore the sequence.
// Each part is terminated with the C0 string terminator (ESC + backslash).
func hyperlink(url, text string) string {
	if url == "" || url == text {
		return text
	}
	st := "\x1b" + "\u005C" // string terminator: ESC \
	open := "\x1b]8;;" + url + st
	close := "\x1b]8;;" + st
	return open + text + close
}

// View implements tea.Model.
func (m *model) View() string {
	switch {
	case m.section == Home:
		return m.viewHome()
	case m.section == Projects && m.projOpen:
		p := m.ctx.profile
		name := ""
		if m.cursor >= 0 && m.cursor < len(p.Projects) {
			name = p.Projects[m.cursor].Name
		}
		return m.viewSection("Projects / "+name, projectDetailContent(p, m.cursor), "↑↓ scroll · b back · q quit")
	case m.section == Projects:
		return m.viewProjects()
	default:
		lines := m.sectionContent(m.section)
		hint := "b back · q quit"
		if len(lines) > m.viewport() {
			hint = "↑↓ scroll · b back · q quit"
		}
		return m.viewSection(m.section.title(), lines, hint)
	}
}

// sectionContent builds the content lines for a flat section.
func (m *model) sectionContent(s Section) []contentLine {
	p := m.ctx.profile
	switch s {
	case About:
		return aboutContent(p)
	case Experience:
		return experienceContent(p)
	case Skills:
		return skillsContent(p)
	case Education:
		return educationContent(p)
	case Resume:
		return resumeContent(p)
	case Contact:
		return contactContent(p)
	}
	return nil
}

// styleFor returns the style for a content line kind.
func (m *model) styleFor(k lineKind) (lipgloss.Style, bool) {
	switch k {
	case kDim:
		return m.st.dim, true
	case kHeading:
		return m.st.heading, true
	case kValue:
		return m.st.value, true
	}
	return m.st.body, false
}

// renderLine turns one content line into styled, wrapped physical lines.
func (m *model) renderLine(cl contentLine, ws int) []string {
	if cl.kind == kSpace {
		return []string{""}
	}
	if cl.kind == kLink {
		return []string{"  " + m.st.link.Render(hyperlink(cl.url, cl.text))}
	}
	if cl.kind == kPre {
		// Preserve internal spacing (diagram alignment); only hard-break
		// lines that cannot fit.
		inner := ws - 2
		if inner < 1 {
			inner = 1
		}
		broken := hardBreak(cl.text, inner)
		out := make([]string, 0, len(broken))
		for _, line := range broken {
			out = append(out, "  "+m.st.body.Render(line))
		}
		return out
	}
	st, _ := m.styleFor(cl.kind)
	var out []string
	for _, w := range wrap(cl.text, ws) {
		out = append(out, "  "+st.Render(w))
	}
	return out
}

// viewHome renders the landing screen: identity, intro and menu.
func (m *model) viewHome() string {
	p := m.ctx.profile
	var b strings.Builder

	b.WriteString(m.st.title.Render("  " + p.Person.Name))
	b.WriteString("\n")
	if p.Person.Role != "" {
		b.WriteString(m.st.subtitle.Render("  " + p.Person.Role))
		b.WriteString("\n")
	}
	if p.Person.Location != "" {
		b.WriteString(m.st.location.Render("  " + p.Person.Location))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	for _, line := range wrap(p.Person.Summary, m.width-4) {
		b.WriteString("  " + m.st.body.Render(line))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	titles := sectionTitles()
	for i, t := range titles {
		entry := itoa(i+1) + ". " + t
		if i == m.cursor {
			b.WriteString(m.st.cursor.Render("  ▸ " + entry))
		} else {
			b.WriteString("    " + m.st.body.Render(entry))
		}
		b.WriteString("\n")
	}
	b.WriteString("    " + m.st.dim.Render("8. Exit"))
	b.WriteString("\n")
	b.WriteString("\n")
	b.WriteString(m.st.footer.Render("  ↑↓/jk move · enter select · 1-8 jump · q quit"))
	return b.String()
}

// renderContent converts logical content lines into styled physical lines.
func (m *model) renderContent(lines []contentLine, ws int) []string {
	phys := make([]string, 0, len(lines)*2)
	for _, cl := range lines {
		phys = append(phys, m.renderLine(cl, ws)...)
	}
	return phys
}

// viewProjects renders the selectable project list, scrolling so the
// selected project stays visible.
func (m *model) viewProjects() string {
	p := m.ctx.profile
	if len(p.Projects) == 0 {
		return m.viewSection("Projects", []contentLine{dim("No projects listed.")}, "b back · q quit")
	}
	blocks := projectsContent(p)

	phys := make([]string, 0, 64)
	blockStart := make([]int, len(blocks))
	for i, block := range blocks {
		blockStart[i] = len(phys)
		for j, cl := range block {
			for k, line := range m.renderLine(cl, m.width-6) {
				if j == 0 && k == 0 && i == m.cursor {
					phys = append(phys, m.st.cursor.Render("▸ "+strings.TrimLeft(line, " ")))
				} else {
					phys = append(phys, line)
				}
			}
		}
	}

	// Keep the selected block's first line in view.
	if start := blockStart[m.cursor]; start < m.scroll {
		m.scroll = start
	} else if start >= m.scroll+m.viewport() {
		m.scroll = start - m.viewport() + 1
	}
	maxScroll := len(phys) - m.viewport()
	if maxScroll < 0 {
		maxScroll = 0
	}
	if m.scroll < 0 {
		m.scroll = 0
	} else if m.scroll > maxScroll {
		m.scroll = maxScroll
	}

	var b strings.Builder
	b.WriteString(m.st.heading.Render("  Projects"))
	b.WriteString("\n")
	b.WriteString("  " + strings.Repeat("─", lipgloss.Width("Projects")))
	b.WriteString("\n\n")
	for _, line := range phys[m.scroll:] {
		b.WriteString(line)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(m.st.footer.Render("  ↑↓ select · enter details · b back · q quit"))
	return b.String()
}

// viewSection renders a titled, scrollable document section.
func (m *model) viewSection(title string, lines []contentLine, hint string) string {
	var b strings.Builder
	b.WriteString(m.st.heading.Render("  " + title))
	b.WriteString("\n")
	b.WriteString("  " + strings.Repeat("─", lipgloss.Width(title)))
	b.WriteString("\n\n")

	phys := m.renderContent(lines, m.width-4)

	start := m.scroll
	if start > len(phys) {
		start = len(phys)
	}
	for _, line := range phys[start:] {
		b.WriteString(line)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(m.st.footer.Render("  " + hint))
	return b.String()
}

// viewport is the number of content lines that fit on screen.
func (m *model) viewport() int {
	h := m.height - 6 // title, rule, spacing, hint, padding
	if h < 1 {
		h = 1
	}
	return h
}

// itoa renders a small non-negative int (avoids importing fmt for 1..8).
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
