// Package sshserver wires the SSH listener, guest authentication policy
// and the interactive session handler.
//
// Security model
//
//   - Guest access: no auth handlers are registered, so the server
//     advertises noClientAuth. Any username is accepted; there is no
//     password, key, or account.
//   - No shell: a session is either the portfolio prompt or a single
//     portfolio command (`ssh host projects`). Both only look names up in
//     a fixed table; no shell or external process is ever spawned.
//   - No subsystems: sftp/scp/etc. requests fail because no subsystem
//     handler is registered.
//   - No forwarding: local/reverse port forwarding, agent forwarding and
//     X11 are all refused (no channel/request handlers are registered).
//   - Limits: bounded concurrent sessions (limiter), protocol idle and
//     absolute timeouts (set on the server), bounded profile fetch.
package sshserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/charmbracelet/ssh"
	wish "github.com/charmbracelet/wish"

	"github.com/chinmay091/ssh-portfolio/internal/profile"
)

// Server is a running (or buildable) SSH portfolio server.
type Server struct {
	srv     *ssh.Server
	limiter *limiter
	profile *profile.Source
	log     *slog.Logger
	wait    time.Duration // max time a session waits for profile data

}

// Options configure the server.
type Options struct {
	Addr          string
	HostKeyPath   string
	IdleTimeout   time.Duration
	MaxTimeout    time.Duration
	MaxSessions   int
	ProfileSource *profile.Source
	ProfileWait   time.Duration
	Logger        *slog.Logger
}

// Build creates the wish server with guest access and the session handler.
// It does not start listening.
func Build(opts Options) (*Server, error) {
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	if opts.ProfileSource == nil {
		return nil, fmt.Errorf("sshserver: a profile source is required")
	}

	s := &Server{
		limiter: newLimiter(opts.MaxSessions),
		profile: opts.ProfileSource,
		log:     opts.Logger,
		wait:    opts.ProfileWait,
	}

	wishSrv, err := wish.NewServer(
		wish.WithAddress(opts.Addr),
		wish.WithHostKeyPath(opts.HostKeyPath),
		wish.WithIdleTimeout(opts.IdleTimeout),
		wish.WithMaxTimeout(opts.MaxTimeout),
		wish.WithMiddleware(
			loggingMiddleware(opts.Logger),
			s.sessionMiddleware(),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("sshserver: building wish server: %w", err)
	}
	s.srv = wishSrv
	return s, nil
}

// Listen binds the TCP listener and starts serving in the background.
func (s *Server) Listen() (net.Addr, error) {
	ln, err := net.Listen("tcp", s.srv.Addr)
	if err != nil {
		return nil, err
	}
	go func() {
		if err := s.srv.Serve(ln); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			s.log.Error("ssh: serve stopped", "error", err)
		}
	}()
	return ln.Addr(), nil
}

// ActiveSessions reports the number of live sessions.
func (s *Server) ActiveSessions() int { return s.limiter.count() }

// Shutdown closes the listener, waits for in-flight handshakes and
// disconnects remaining sessions.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}

// loggingMiddleware logs each connection (user + source, no secrets) and
// each disconnection with its duration.
func loggingMiddleware(l *slog.Logger) wish.Middleware {
	return func(next ssh.Handler) ssh.Handler {
		return func(sess ssh.Session) {
			start := time.Now()
			l.Info("ssh: connection",
				"user", sess.User(),
				"src", sess.RemoteAddr().String(),
			)
			next(sess)
			l.Info("ssh: disconnected",
				"user", sess.User(),
				"src", sess.RemoteAddr().String(),
				"duration", time.Since(start).Round(time.Second),
			)
		}
	}
}
