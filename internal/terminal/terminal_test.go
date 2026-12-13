package terminal

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/chinmay091/ssh-portfolio/internal/profile"
)

const testProfileJSON = `{
  "meta": {"site_url": "https://example.dev/"},
  "profile": {
    "name": "Chinmay Shinde",
    "role": "Backend Engineer | AI Engineer",
    "summary": "Backend engineer working on LLM systems and high-throughput data platforms.",
    "location": "Mumbai, India",
    "availability": "Open to opportunities",
    "resume": "resume/chinmay-shinde.pdf",
    "contact": {
      "email": "me@chinmay.dev",
      "linkedin": "https://linkedin.com/in/chinmay-shinde",
      "github": "https://github.com/chinmay091"
    }
  },
  "metrics": [{"value": "4+", "label": "Years of experience"}],
  "experience": [{
    "company": "TCS", "role": "Backend Engineer",
    "location": "Mumbai, India", "dates": "2024 - Present",
    "points": ["Built Go APIs serving 1M requests/day"]
  }],
  "projects": [
    {"slug": "a", "name": "LLM Gateway", "description": "Unified gateway for LLM APIs.",
     "repo": "https://github.com/chinmay091/llm-gateway", "stack": ["Go"],
     "metrics": ["42x faster"], "architecture": ["Stateless Go service"]},
    {"slug": "b", "name": "Data Pipeline", "description": "Batch and streaming ETL.",
     "repo": "https://github.com/chinmay091/pipeline", "stack": ["Python"]}
  ],
  "skills": [{"group": "Backend", "items": ["Go", "Node.js"]}],
  "education": [{
    "school": "Pune University", "degree": "B.E. Computer",
    "location": "Pune, India", "dates": "2020 - 2024", "cgpa": "8.71"
  }],
  "extracurriculars": []
}`

func newTestModel(t *testing.T) *model {
	t.Helper()
	p, err := profile.Parse([]byte(testProfileJSON))
	if err != nil {
		t.Fatalf("parse test profile: %v", err)
	}
	return New(p, lipgloss.DefaultRenderer(), 100, 30).(*model)
}

// specialKeyTypes maps key names to bubbletea key types, as the real
// input reader delivers them (no runes, typed key).
var specialKeyTypes = map[string]tea.KeyType{
	"up":     tea.KeyUp,
	"down":   tea.KeyDown,
	"left":   tea.KeyLeft,
	"right":  tea.KeyRight,
	"enter":  tea.KeyEnter,
	"pgup":   tea.KeyPgUp,
	"pgdown": tea.KeyPgDown,
}

// press feeds a sequence of keys into the model, simulating how the real
// input reader delivers them: printable characters as single-rune events,
// special keys by their key type.
func press(m *model, keys ...string) *model {
	for _, k := range keys {
		var msg tea.Msg
		if typ, ok := specialKeyTypes[k]; ok {
			msg = tea.KeyMsg{Type: typ}
		} else {
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		_, _ = m.Update(msg)
	}
	return m
}

func TestMenuNavigation(t *testing.T) {
	m := newTestModel(t)
	if m.section != Home {
		t.Fatalf("initial section = %v", m.section)
	}
	press(m, "down")
	if m.cursor != 1 {
		t.Errorf("cursor after down = %d", m.cursor)
	}
	press(m, "up", "up")
	if m.cursor != len(sections)-1 { // wraps to last entry
		t.Errorf("cursor after wrap = %d, want %d", m.cursor, len(sections)-1)
	}
	press(m, "enter")
	if m.section != Contact { // last menu entry is Contact
		t.Errorf("section after enter = %v", m.section)
	}
	press(m, "b")
	if m.section != Home {
		t.Errorf("section after b = %v", m.section)
	}
}

func TestNumberShortcuts(t *testing.T) {
	m := newTestModel(t)
	press(m, "3")
	if m.section != Projects {
		t.Errorf("section after '3' = %v, want Projects", m.section)
	}
	press(m, "1")
	if m.section != About {
		t.Errorf("section after '1' = %v, want About", m.section)
	}
	press(m, "b", "8")
	if !m.quit {
		t.Error("expected quit after '8'")
	}
}

func TestQuitKey(t *testing.T) {
	m := newTestModel(t)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if !m.quit {
		t.Error("quit flag not set")
	}
	if cmd == nil {
		t.Error("expected tea.Quit command")
	}
}

func TestProjectsDrilldown(t *testing.T) {
	m := newTestModel(t)
	press(m, "3") // Projects
	if m.projOpen {
		t.Fatal("projOpen should start false")
	}
	press(m, "down")
	if m.cursor != 1 {
		t.Fatalf("project cursor = %d", m.cursor)
	}
	press(m, "enter")
	if !m.projOpen {
		t.Fatal("expected project detail to open")
	}
	if got := m.View(); !strings.Contains(got, "Data Pipeline") {
		t.Error("detail view missing project name")
	}
	press(m, "b")
	if m.projOpen {
		t.Fatal("expected to return to project list")
	}
}

func TestScrollClamp(t *testing.T) {
	m := newTestModel(t)
	press(m, "2") // Experience
	for i := 0; i < 30; i++ {
		press(m, "down")
	}
	if m.scroll > m.maxScroll() {
		t.Errorf("scroll %d exceeds max scroll %d", m.scroll, m.maxScroll())
	}
	for i := 0; i < 40; i++ {
		press(m, "up")
	}
	if m.scroll < 0 {
		t.Error("scroll went negative")
	}
}

// TestMultiRuneBurst verifies that a coalesced burst of characters (fast
// typing or a paste, delivered as one multi-rune event) is processed one
// character at a time. Regression test: "bbq" used to be ignored because
// the handler compared the whole "bbq" string.
func TestMultiRuneBurst(t *testing.T) {
	m := newTestModel(t)
	press(m, "3") // Projects list
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("bbq")})
	if !m.quit {
		t.Fatal("expected quit from coalesced 'bbq' burst")
	}

	// '1' then 'b' in one event: open About, then go back home.
	m2 := newTestModel(t)
	_, _ = m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1b")})
	if m2.section != Home {
		t.Errorf("section after '1b' burst = %v, want Home", m2.section)
	}
}
