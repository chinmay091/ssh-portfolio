package sshserver

import (
	"context"
	"fmt"
	"io"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	wishbubbletea "github.com/charmbracelet/wish/bubbletea"

	"github.com/chinmay091/ssh-portfolio/internal/terminal"
)

// sessionMiddleware is the leaf middleware — the only code path visitors
// ever reach. Every request is funneled through handleSession.
func (s *Server) sessionMiddleware() wish.Middleware {
	return func(_ ssh.Handler) ssh.Handler {
		return func(sess ssh.Session) {
			s.handleSession(sess)
		}
	}
}

// handleSession runs the portfolio for one connection.
func (s *Server) handleSession(sess ssh.Session) {
	// 1. Command execution is never allowed. `ssh host "cmd"` arrives as
	//    an exec request; reject it explicitly.
	if cmd := sess.RawCommand(); cmd != "" {
		fmt.Fprintln(sess.Stderr(), "This host runs an interactive portfolio — command execution is not available.")
		_ = sess.Exit(1)
		_ = sess.Close()
		return
	}

	// 2. Enforce the concurrent-session limit (resource exhaustion guard).
	if !s.limiter.try() {
		fmt.Fprintln(sess.Stderr(), "All visitor slots are busy right now. Please try again in a minute.")
		_ = sess.Exit(1)
		_ = sess.Close()
		return
	}
	defer s.limiter.done()

	s.incActive()
	defer s.decActive()

	// 3. An interactive terminal is required.
	pty, winch, ok := sess.Pty()
	if !ok {
		fmt.Fprintln(sess.Stderr(), "The portfolio needs an interactive terminal.")
		fmt.Fprintln(sess.Stderr(), "Connect with a normal interactive SSH session, e.g.: ssh chinmay.dev")
		_ = sess.Exit(1)
		_ = sess.Close()
		return
	}

	// 4. Load the latest profile data (bounded wait, graceful failure).
	ctx, cancel := context.WithTimeout(sess.Context(), s.wait)
	prof, err := s.profile.Load(ctx)
	cancel()
	if err != nil {
		s.log.Error("session: profile load failed", "error", err)
		fmt.Fprintln(sess.Stderr(), "Profile data is temporarily unavailable. Please try again later.")
		_ = sess.Exit(1)
		_ = sess.Close()
		return
	}

	// 5. Run the interactive UI.
	r := wishbubbletea.MakeRenderer(sess)
	m := terminal.New(prof, r, pty.Window.Width, pty.Window.Height)
	p := tea.NewProgram(m,
		tea.WithInput(sess),
		tea.WithOutput(sess),
		tea.WithoutSignalHandler(),
	)

	stop := make(chan struct{})
	defer close(stop)

	// Forward window resize events to the program.
	go func() {
		for {
			select {
			case <-stop:
				return
			case w := <-winch:
				p.Send(tea.WindowSizeMsg{Width: w.Width, Height: w.Height})
			}
		}
	}()

	// Disconnect (client hangup, idle/absolute timeout) stops the UI.
	go func() {
		select {
		case <-sess.Context().Done():
			p.Quit()
		case <-stop:
		}
	}()

	if _, err := p.Run(); err != nil {
		s.log.Error("session: ui exited with error", "error", err)
	}
	p.Kill()

	// Graceful sign-off, then a clean exit status.
	_, _ = io.WriteString(sess.Stderr(), "\r\nThanks for visiting — chinmay.dev\r\n")
	_ = sess.Exit(0)
}

func (s *Server) incActive() {
	s.mu.Lock()
	s.active++
	s.mu.Unlock()
}

func (s *Server) decActive() {
	s.mu.Lock()
	s.active--
	s.mu.Unlock()
}
