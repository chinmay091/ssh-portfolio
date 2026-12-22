package terminal

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/chinmay091/ssh-portfolio/internal/profile"
)

// realProfile is the data visitors get, so these tests also check its
// content: that it parses, fits and has no gaps.
func realProfile(t *testing.T) *profile.Profile {
	t.Helper()
	data, err := os.ReadFile("../../data/profile.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := profile.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func run(t *testing.T, p *profile.Profile, line string, width int, color bool) string {
	t.Helper()
	var b bytes.Buffer
	if err := Run(&b, p, line, width, color); err != nil {
		t.Fatalf("%q: %v", line, err)
	}
	return b.String()
}

// everyLine lists every command line that produces a page.
func everyLine(p *profile.Profile) []string {
	lines := append([]string{""}, commandNames()...)
	for _, name := range projectNames(p) {
		lines = append(lines, "projects "+name)
	}
	return lines
}

func TestWelcomeFitsTheSmallestCommonTerminal(t *testing.T) {
	out := run(t, realProfile(t), "", 80, false)
	// One blank line and the prompt follow it.
	if n := strings.Count(out, "\n") + 2; n > 24 {
		t.Errorf("welcome needs %d rows, want at most 24:\n%s", n, out)
	}
}

func TestPagesStayInsideTheWindow(t *testing.T) {
	p := realProfile(t)
	for _, width := range []int{40, 80, 200} {
		for _, line := range everyLine(p) {
			for _, row := range strings.Split(run(t, p, line, width, true), "\n") {
				if ansi.StringWidth(row) > min(width, maxWidth) && !strings.Contains(row, "https://") {
					t.Errorf("%q at width %d: too wide: %q", line, width, ansi.Strip(row))
				}
			}
		}
	}
}

func TestPlainOutputHasNoEscapes(t *testing.T) {
	p := realProfile(t)
	for _, line := range everyLine(p) {
		plain := run(t, p, line, 80, false)
		if strings.Contains(plain, "\x1b") {
			t.Errorf("%q: escape sequence in plain output", line)
		}
		if colored := run(t, p, line, 80, true); ansi.Strip(colored) != plain {
			t.Errorf("%q: colored and plain text differ", line)
		}
	}
}

func TestPagesShowTheProfile(t *testing.T) {
	p := realProfile(t)
	for line, want := range map[string][]string{
		"about":       {"St. Francis", "Computer Society of India", "Football, Gym, Trekking", p.Meta.SourceURL},
		"projects":    projectNames(p),
		"experience":  {"Prodyt", "Lorien Finance", "Prodigy Infotech"},
		"skills":      {"PostgreSQL", "Go"},
		"contact":     {p.Person.Contact.Email, p.Person.Contact.GitHub, p.Person.Contact.LinkedIn},
		"resume":      {p.Person.Contact.Email, "Prodyt", "Viaggio", "PostgreSQL", "St. Francis", "Computer Society of India", "Trekking"},
		"help":        commandNames(),
		"projects vi": {"Viaggio", "482,645", "https://github.com/chinmay091/Viaggio"},
	} {
		out := run(t, p, line, 80, false)
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("%q: missing %q", line, w)
			}
		}
	}
}

func TestHobbyLinks(t *testing.T) {
	const url = "https://example.com/treks"
	p := realProfile(t)
	p.Hobbies = []profile.Hobby{{Name: "Gym"}, {Name: "Trekking", URL: url}}
	out := run(t, p, "about", 80, false)
	if !strings.Contains(out, "Gym, Trekking\nTrekking  "+url+"\n") {
		t.Errorf("link not shown below the hobbies:\n%s", out)
	}
	p.Hobbies = nil
	if strings.Contains(run(t, p, "about", 80, false), "Hobbies") {
		t.Error("empty hobbies section shown")
	}
}

func TestInputIsForgiving(t *testing.T) {
	p := realProfile(t)
	for line, same := range map[string]string{
		"PROJECTS":                    "projects",
		"project":                     "projects",
		"exp":                         "experience",
		"ls":                          "help",
		"  skills  ":                  "skills",
		"viaggio":                     "projects viaggio",
		"projects knowledge platform": "projects knowledge-platform",
		"projects Cloud":              "projects cloudvault",
	} {
		if run(t, p, line, 80, false) != run(t, p, same, 80, false) {
			t.Errorf("%q should give the same page as %q", line, same)
		}
	}
}

func TestUnknownInputIsRefusedSafely(t *testing.T) {
	p := realProfile(t)
	for _, line := range []string{
		"id", "ex", "projects nope", "projects; id", "projects $(id)", "../../etc/passwd",
		"\x1b[2Jboo", "\x1b]0;title\x07", strings.Repeat("a", 100_000),
	} {
		var b bytes.Buffer
		err := Run(&b, p, line, 80, true)
		if err == nil {
			t.Errorf("%.40q was accepted", line)
			continue
		}
		if b.Len() > 0 || len(err.Error()) > 200 || strings.ContainsAny(err.Error(), "\x1b\x07") {
			t.Errorf("%.40q: unsafe reply %.200q", line, err)
		}
	}
}

func TestComplete(t *testing.T) {
	p := realProfile(t)
	for in, want := range map[string]string{
		"":              "",
		"pro":           "projects",
		"exp":           "expe", // experience or expenseease
		"expe":          "expe",
		"exper":         "experience",
		"v":             "viaggio",
		"projects v":    "projects viaggio",
		"projects Know": "projects knowledge-platform",
		"skills v":      "skills v",
		"zzz":           "zzz",
	} {
		if got := complete(p, in); got != want {
			t.Errorf("complete(%q) = %q, want %q", in, got, want)
		}
	}
}

// typed runs a shell on fixed keyboard input and returns the screen output.
func typed(t *testing.T, keys string) string {
	t.Helper()
	var out bytes.Buffer
	sh := NewShell(struct {
		io.Reader
		io.Writer
	}{strings.NewReader(keys), &out}, realProfile(t), 80, 24, false)
	if err := sh.Run(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestShellKeys(t *testing.T) {
	const bye, skillsPage, unknown = "Thanks for visiting", "Grafana", "unknown command"
	for name, tc := range map[string]struct {
		keys      string
		want, not string
	}{
		"exit":                       {"exit\rskills\r", bye, skillsPage},
		"q":                          {"q\rskills\r", bye, skillsPage},
		"ctrl+d leaves":              {"\x04skills\r", bye, skillsPage},
		"ctrl+c leaves when empty":   {"\x03skills\r", bye, skillsPage},
		"ctrl+c cancels a line":      {"garbage\x03skills\r", skillsPage, unknown},
		"tab completes":              {"ski\t\r", skillsPage, unknown},
		"up arrow recalls":           {"skills\rclear\r\x1b[A\x1b[A\r", skillsPage, unknown},
		"disconnect":                 {"", bye, unknown},
		"unknown keeps the session":  {"nope\rskills\r", skillsPage, "panic"},
		"empty lines are not errors": {"\r\r\r", bye, unknown},
	} {
		out := typed(t, tc.keys)
		if !strings.Contains(out, tc.want) || strings.Contains(out, tc.not) {
			t.Errorf("%s: got %q", name, out[max(0, len(out)-300):])
		}
	}
	if n := strings.Count(typed(t, "skills\r\x1b[A\r"), skillsPage); n != 2 {
		t.Errorf("up arrow + enter showed skills %d times, want 2", n)
	}
}
