package terminal

import (
	"errors"
	"io"
	"strings"
	"sync/atomic"

	"golang.org/x/term"

	"github.com/chinmay091/ssh-portfolio/internal/profile"
)

const promptText = "visitor@chinmay:~$ "

// Shell is the interactive prompt of one visitor.
type Shell struct {
	term  *term.Terminal
	in    *input
	out   io.Writer
	prof  *profile.Profile
	color bool
	width atomic.Int64 // Resize is called from another goroutine
}

// NewShell builds a prompt on the visitor's terminal.
func NewShell(rw io.ReadWriter, p *profile.Profile, width, height int, color bool) *Shell {
	in := &input{r: rw}
	s := &Shell{in: in, out: rw, prof: p, color: color}
	s.term = term.NewTerminal(struct {
		io.Reader
		io.Writer
	}{in, rw}, newPage(width, color).style("1;32", strings.TrimSpace(promptText))+" ")
	s.term.AutoCompleteCallback = s.onKey
	s.Resize(width, height)
	return s
}

// Resize follows the visitor's window size.
func (s *Shell) Resize(width, height int) {
	if width < minWidth {
		width = defaultWidth
	}
	s.width.Store(int64(width))
	_ = s.term.SetSize(width, max(height, 1))
}

// Run shows the welcome page and then executes commands until the visitor
// leaves or disconnects.
func (s *Shell) Run() error {
	s.exec("")
	for {
		line, err := s.term.ReadLine()
		if s.in.closed || errors.Is(err, io.EOF) { // Ctrl+C, Ctrl+D or gone
			_, _ = io.WriteString(s.out, "\r\n")
			s.exec("exit")
			return nil
		}
		if err != nil {
			return err
		}
		switch line = strings.TrimSpace(line); line {
		case "":
			continue
		case "clear":
			_, _ = io.WriteString(s.out, "\x1b[H\x1b[2J")
			continue
		}
		s.exec(line)
		if c := findCommand(strings.Fields(line)[0]); c != nil && c.name == "exit" {
			return nil
		}
	}
}

func (s *Shell) exec(line string) {
	if err := Run(s.term, s.prof, line, int(s.width.Load()), s.color); err != nil {
		_, _ = io.WriteString(s.term, err.Error()+"\n")
	}
	if line != "exit" {
		_, _ = io.WriteString(s.term, "\n")
	}
}

// onKey handles the keys the line editor leaves to us.
func (s *Shell) onKey(line string, pos int, key rune) (string, int, bool) {
	switch key {
	case keyInterrupt: // like a shell, but leaves when there is nothing to cancel
		s.in.closed = line == ""
		return "", 0, true
	case '\t':
		done := complete(s.prof, line[:pos])
		return done + line[pos:], len(done), true
	}
	return "", 0, false
}

// keyInterrupt stands in for Ctrl+C. The line editor would treat Ctrl+C as
// the end of the session even in the middle of a line, so input swaps it for
// a control character that the editor passes on to onKey.
const keyInterrupt = 0x07

type input struct {
	r      io.Reader
	closed bool
}

func (i *input) Read(b []byte) (int, error) {
	if i.closed {
		return 0, io.EOF
	}
	n, err := i.r.Read(b)
	for j, c := range b[:n] {
		if c == 0x03 {
			b[j] = keyInterrupt
		}
	}
	return n, err
}
