package sshserver

import (
	"context"
	"fmt"

	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"

	"github.com/chinmay091/ssh-portfolio/internal/terminal"
)

// exitUnknownCommand is what a POSIX shell returns for "command not found".
const exitUnknownCommand = 127

// sessionMiddleware is the only code path visitors ever reach.
func (s *Server) sessionMiddleware() wish.Middleware {
	return func(ssh.Handler) ssh.Handler {
		return func(sess ssh.Session) { _ = sess.Exit(s.handleSession(sess)) }
	}
}

// handleSession serves one visitor and returns the exit status.
func (s *Server) handleSession(sess ssh.Session) int {
	if !s.limiter.try() {
		fmt.Fprintln(sess.Stderr(), "All visitor slots are busy right now. Please try again in a minute.")
		return 1
	}
	defer s.limiter.done()

	ctx, cancel := context.WithTimeout(sess.Context(), s.wait)
	prof, err := s.profile.Load(ctx)
	cancel()
	if err != nil {
		s.log.Error("session: profile load failed", "error", err)
		fmt.Fprintln(sess.Stderr(), "Profile data is temporarily unavailable. Please try again later.")
		return 1
	}

	pty, winch, isTerminal := sess.Pty()
	color := isTerminal && pty.Term != "dumb"

	// `ssh host projects`: run one portfolio command and leave. This is a
	// lookup in the portfolio's own command table, not a shell. Without a
	// terminal there is no prompt either, so that prints the welcome page.
	if cmd := sess.RawCommand(); cmd != "" || !isTerminal {
		if err := terminal.Run(sess, prof, cmd, pty.Window.Width, color); err != nil {
			fmt.Fprintln(sess.Stderr(), err)
			return exitUnknownCommand
		}
		return 0
	}

	sh := terminal.NewShell(sess, prof, pty.Window.Width, pty.Window.Height, color)
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			select {
			case w, ok := <-winch:
				if !ok {
					return
				}
				sh.Resize(w.Width, w.Height)
			case <-done:
				return
			}
		}
	}()
	if err := sh.Run(); err != nil {
		s.log.Debug("session: ended early", "error", err) // dropped connection or timeout
	}
	return 0
}
