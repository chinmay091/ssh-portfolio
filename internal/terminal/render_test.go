package terminal

import (
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/chinmay091/ssh-portfolio/internal/profile"
)

func TestViewRendersSections(t *testing.T) {
	cases := []struct {
		key  string
		want string
	}{
		{"1", "Open to opportunities"},          // About status
		{"1", "Backend engineer"},               // About summary
		{"2", "TCS"},                            // Experience
		{"2", "2024 - Present"},                 // Experience dates
		{"3", "LLM Gateway"},                    // Projects list
		{"4", "Backend"},                        // Skills group
		{"4", "Node.js"},                        // Skills item
		{"5", "Pune University"},                // Education
		{"5", "8.71"},                           // Education CGPA
		{"6", "chinmay-shinde.pdf"},             // Resume
		{"7", "me@chinmay.dev"},                 // Contact email
		{"7", "linkedin.com/in/chinmay-shinde"}, // Contact link
	}
	for _, tc := range cases {
		m := newTestModel(t)
		press(m, tc.key)
		got := m.View()
		if !strings.Contains(got, tc.want) {
			t.Errorf("section %s: view missing %q", tc.key, tc.want)
		}
	}
}

func TestHomeView(t *testing.T) {
	m := newTestModel(t)
	got := m.View()
	for _, want := range []string{
		"Chinmay Shinde",
		"Backend Engineer | AI Engineer",
		"Mumbai, India",
		"About Me",
		"Professional Experience",
		"Projects",
		"Technical Skills",
		"Education",
		"Resume",
		"Contact",
		"Exit",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("home view missing %q", want)
		}
	}
}

func TestWrap(t *testing.T) {
	if got := wrap("hello world", 20); len(got) != 1 || got[0] != "hello world" {
		t.Errorf("wrap short = %v", got)
	}
	got := wrap("aa bb cc dd", 6)
	if len(got) < 2 {
		t.Fatalf("wrap = %v", got)
	}
	for _, line := range got {
		if len(line) > 6 {
			t.Errorf("line too long: %q", line)
		}
	}
	// Hard-breaks long words.
	if joined := strings.Join(wrap("abcdefghijklmnop", 5), "|"); joined != "abcde|fghij|klmno|p" {
		t.Errorf("hard break = %q", joined)
	}
	if got := wrap("", 10); len(got) != 1 || got[0] != "" {
		t.Errorf("wrap empty = %v", got)
	}
}

// TestWrapWithANSI ensures styled content wraps by visible width, and that
// the wrapped lines render cleanly.
func TestWrapWithANSI(t *testing.T) {
	style := lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	s := style.Render("alpha beta gamma delta")
	lines := wrap(s, 20)
	for _, line := range lines {
		if visibleWidth(line) > 20 {
			t.Errorf("visible width %d exceeds 20: %q", visibleWidth(line), line)
		}
	}
}

// TestProjectDetailPreservesDiagramAlignment verifies architecture
// diagrams keep their internal spacing (no word reflow) when rendered.
func TestProjectDetailPreservesDiagramAlignment(t *testing.T) {
	data, err := os.ReadFile("../data/profile.json")
	if err != nil {
		t.Skipf("real profile data not available: %v", err)
	}
	p, err := profile.Parse(data)
	if err != nil {
		t.Fatalf("parse real profile: %v", err)
	}
	if len(p.Projects) == 0 || len(p.Projects[0].Architecture) == 0 {
		t.Skip("profile has no architecture diagrams to check")
	}
	rm := New(p, lipgloss.DefaultRenderer(), 100, 30).(*model)
	press(rm, "3", "enter") // Projects -> first project detail
	got := rm.View()

	// Every diagram line must survive verbatim (with the 2-space indent):
	// multiple-space alignment must not be collapsed by word wrapping.
	for i, line := range p.Projects[0].Architecture {
		if !strings.Contains(got, "  "+line) {
			t.Errorf("architecture line %d not preserved verbatim: %q", i, line)
		}
	}
}
