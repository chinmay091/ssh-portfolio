// Package terminal implements the interactive Bubble Tea portfolio UI.
package terminal

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/ssh"

	"github.com/chinmay091/ssh-portfolio/internal/profile"
)

// Section identifies a navigable portfolio screen.
type Section int

const (
	// Home is the landing screen with the navigation menu.
	Home Section = iota
	// About shows the professional summary and areas of interest.
	About
	// Experience lists professional experience.
	Experience
	// Projects lists projects with a detail drill-down.
	Projects
	// Skills lists technical skills by category.
	Skills
	// Education shows academic background.
	Education
	// Resume shows the resume link and a text resume.
	Resume
	// Contact shows contact details and links.
	Contact
)

// sections is the ordered navigation menu.
var sections = []Section{About, Experience, Projects, Skills, Education, Resume, Contact}

// sectionNames maps Section -> display name (indexed by Section value).
var sectionNames = []string{"Home", "About Me", "Professional Experience", "Projects", "Technical Skills", "Education", "Resume", "Contact"}

// title returns the display name of the section.
func (s Section) title() string {
	if s >= 0 && int(s) < len(sectionNames) {
		return sectionNames[s]
	}
	return ""
}

// sectionTitles returns the human-readable title for each menu entry.
func sectionTitles() []string {
	return []string{
		"About Me",
		"Professional Experience",
		"Projects",
		"Technical Skills",
		"Education",
		"Resume",
		"Contact",
	}
}

// contextData carries per-connection state that the UI must not guess.
type contextData struct {
	profile *profile.Profile
	session ssh.Session
}

// model is the Bubble Tea model for one visitor.
type model struct {
	ctx      *contextData
	st       *styles
	width    int
	height   int
	section  Section
	cursor   int  // index into the current list (menu or project list)
	projOpen bool // currently viewing a single project detail
	scroll   int  // scroll offset (lines) inside a content view
	quit     bool
}

// New builds a model from a resolved profile and its ssh session.
// width/height come from the client's PTY window; they seed the initial
// size because tea cannot query an ssh session's dimensions directly.
func New(p *profile.Profile, r *lipgloss.Renderer, width, height int) tea.Model {
	if width < 20 {
		width = 80
	}
	if height < 5 {
		height = 24
	}
	return &model{
		ctx:     &contextData{profile: p},
		st:      newStyles(r),
		width:   width,
		height:  height,
		section: Home,
	}
}

// Init starts the Bubble Tea program.
func (m *model) Init() tea.Cmd {
	return nil
}
