package terminal

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Update implements tea.Model.
func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Resize events arrive from the SSH winch channel.
		m.width, m.height = msg.Width, msg.Height
		m.clamp()
	case tea.KeyMsg:
		m.handleKey(msg)
		if m.quit {
			return m, tea.Quit
		}
	}
	return m, nil
}

// handleKey routes a key event. The key map (spec):
//
//	Up/Down (or j/k)  navigate the menu / select projects / scroll
//	Enter/Right       select / open detail
//	Left / b          go back (section -> home, detail -> list)
//	1-8               jump to a menu item (home only); 8 exits
//	q / Ctrl+C        quit
func (m *model) handleKey(msg tea.KeyMsg) {
	if m.quit {
		return
	}
	// A burst of quickly typed characters (or a paste) arrives as one
	// multi-rune message; process each character as its own keypress.
	for _, k := range keyEvents(msg) {
		m.handleOneKey(k)
		if m.quit {
			return
		}
	}
}

// keyEvents maps a tea.KeyMsg to the logical keys it represents: one per
// rune for printable input, or the key name for special keys (arrows,
// enter, ctrl+c, ...).
func keyEvents(msg tea.KeyMsg) []string {
	if len(msg.Runes) > 0 {
		out := make([]string, 0, len(msg.Runes))
		for _, r := range msg.Runes {
			out = append(out, string(r))
		}
		return out
	}
	return []string{msg.String()}
}

// handleOneKey routes a single logical key. The key map (spec):
//
//	Up/Down (or j/k)  navigate the menu / select projects / scroll
//	Enter/Right       select / open detail
//	Left / b          go back (section -> home, detail -> list)
//	1-8               jump to a menu item (home only); 8 exits
//	q / Ctrl+C        quit
func (m *model) handleOneKey(k string) {
	switch k {
	case "q", "ctrl+c":
		m.quit = true
		return
	}

	// Number shortcuts work from any screen: 1-7 jump straight to a
	// section, 8 exits.
	if n, ok := digit(k); ok {
		if n == 8 {
			m.quit = true
			return
		}
		m.openSection(sections[n-1])
		return
	}

	// Home menu.
	if m.section == Home {
		switch k {
		case "up", "k":
			m.cursor = (m.cursor + len(sections) - 1) % len(sections)
		case "down", "j":
			m.cursor = (m.cursor + 1) % len(sections)
		case "enter", "right":
			m.openSection(sections[m.cursor])
		}
		return
	}

	// Project detail page: scroll within the page, back returns to the list.
	if m.section == Projects && m.projOpen {
		switch k {
		case "up", "k":
			m.scroll--
		case "down", "j", "pgdown":
			m.scroll++
		case "left", "b":
			m.projOpen = false
			m.scroll = 0
		}
		m.clamp()
		return
	}

	// Projects list: up/down move the selection, enter opens the detail.
	if m.section == Projects {
		n := len(m.ctx.profile.Projects)
		switch k {
		case "left", "b":
			m.goHome()
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j", "pgdown":
			if n > 0 && m.cursor < n-1 {
				m.cursor++
			}
		case "enter", "right":
			if n > 0 {
				m.projOpen = true
				m.scroll = 0
			}
		}
		m.clamp()
		return
	}

	// Flat sections (About, Experience, Skills, Education, Resume, Contact):
	// scroll and go back.
	switch k {
	case "left", "b":
		m.goHome()
	case "up", "k":
		m.scroll--
	case "down", "j", "pgdown":
		m.scroll++
	}
	m.clamp()
}

// openSection enters a section, resetting list state.
func (m *model) openSection(s Section) {
	m.section = s
	m.cursor = 0
	m.scroll = 0
	m.projOpen = false
}

// digit reports whether s is a single digit 1-8 (menu shortcuts).
func digit(s string) (int, bool) {
	if len(s) != 1 {
		return 0, false
	}
	if c := s[0]; c >= '1' && c <= '8' {
		return int(c - '0'), true
	}
	return 0, false
}

// goHome returns to the home menu, keeping the last menu position.
func (m *model) goHome() {
	m.section = Home
	m.projOpen = false
	m.scroll = 0
}

// clamp keeps the cursor and scroll offset within valid bounds.
func (m *model) clamp() {
	switch {
	case m.section == Home:
		m.scroll = 0
	case m.section == Projects && !m.projOpen:
		m.scroll = 0
		if n := len(m.ctx.profile.Projects); n > 0 && m.cursor >= n {
			m.cursor = n - 1
		}
	default:
		if max := m.maxScroll(); m.scroll > max {
			m.scroll = max
		}
		if m.scroll < 0 {
			m.scroll = 0
		}
	}
}

// maxScroll is the largest scroll offset the current view can reach.
func (m *model) maxScroll() int {
	var phys []string
	if m.section == Projects {
		if m.cursor < len(m.ctx.profile.Projects) {
			phys = m.renderContent(projectDetailContent(m.ctx.profile, m.cursor), m.width-4)
		}
	} else {
		phys = m.renderContent(m.sectionContent(m.section), m.width-4)
	}
	if max := len(phys) - m.viewport(); max > 0 {
		return max
	}
	return 0
}
