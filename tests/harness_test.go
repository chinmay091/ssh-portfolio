// Package tests contains SSH-level integration tests. They start a real
// server on a loopback port and drive it with a real SSH client,
// covering guest access, the prompt, direct commands, and the security
// restrictions (no shell, no subsystems, no forwarding, limits).
package tests

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	gossh "golang.org/x/crypto/ssh"

	"github.com/chinmay091/ssh-portfolio/internal/profile"
	"github.com/chinmay091/ssh-portfolio/internal/sshserver"
)

const uiMarker = "CHINMAY SHINDE"

const busyMarker = "All visitor slots are busy"

// safeBuf is a concurrency-safe bytes.Buffer: the SSH session's pipe
// goroutine writes while the test goroutine reads.
type safeBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

// Write implements io.Writer.
func (s *safeBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

// String returns the buffer contents under the lock.
func (s *safeBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// startServer builds and starts an SSH server on an ephemeral loopback
// port using the fixed test profile, so that new content in
// data/profile.json cannot break these tests.
func startServer(t *testing.T, maxSessions int) (string, func()) {
	t.Helper()
	return startServerOn(t, "127.0.0.1:0", maxSessions)
}

func startServerOn(t *testing.T, listen string, maxSessions int) (string, func()) {
	t.Helper()
	tmp := t.TempDir()
	profilePath := filepath.Join(tmp, "profile.json")
	data, err := os.ReadFile("../internal/profile/testdata/profile.json")
	if err != nil {
		t.Fatalf("reading profile: %v", err)
	}
	if err := os.WriteFile(profilePath, data, 0o644); err != nil {
		t.Fatalf("writing profile: %v", err)
	}

	srv, err := sshserver.Build(sshserver.Options{
		Addr:          listen,
		HostKeyPath:   filepath.Join(tmp, "host_key"),
		IdleTimeout:   5 * time.Minute,
		MaxTimeout:    10 * time.Minute,
		MaxSessions:   maxSessions,
		ProfileSource: profile.NewSource(nil, &profile.FileSource{Path: profilePath}, nil),
		ProfileWait:   10 * time.Second,
	})
	if err != nil {
		t.Fatalf("building server: %v", err)
	}
	addr, err := srv.Listen()
	if err != nil {
		t.Fatalf("listening: %v", err)
	}
	return addr.String(), func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
}

// dial connects as a guest. No Auth methods: the "none" method must be
// accepted, exactly like `ssh user@host` on a NoClientAuth server.
func dial(t *testing.T, addr, user string) *gossh.Client {
	t.Helper()
	cl, err := gossh.Dial("tcp", addr, &gossh.ClientConfig{
		User:            user,
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	})
	if err != nil {
		t.Fatalf("dialing as %q: %v", user, err)
	}
	return cl
}

// ptySession opens a pty-backed session with merged stdio on buf and a
// stdin pipe. The Shell() request is what makes the server run the
// session handler (exactly like `ssh host` does after allocating the pty).
// StdinPipe must be taken before Shell(), which starts the session.
func ptySession(t *testing.T, cl *gossh.Client, buf *safeBuf) (*gossh.Session, io.WriteCloser) {
	t.Helper()
	sess, err := cl.NewSession()
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	if err := sess.RequestPty("xterm-256color", 30, 100, gossh.TerminalModes{}); err != nil {
		t.Fatalf("requesting pty: %v", err)
	}
	sess.Stdout = buf
	sess.Stderr = buf
	t.Cleanup(func() { _ = sess.Close() })
	stdin, err := sess.StdinPipe()
	if err != nil {
		t.Fatalf("stdin pipe: %v", err)
	}
	if err := sess.Shell(); err != nil {
		t.Fatalf("shell request: %v", err)
	}
	return sess, stdin
}

// expect polls buf until it contains marker or the deadline passes.
func expect(buf *safeBuf, marker string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if strings.Contains(buf.String(), marker) {
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

// trim escapes control characters out of s so the whole stream can be
// shown in a readable failure message.
func trim(s string) string {
	s = strings.ReplaceAll(s, "\x1b", "·")
	s = strings.ReplaceAll(s, "\r", "⏎\n")
	return s
}

// tail returns the last n chars of s.
func tail(s string) string {
	const n = 300
	if len(s) > n {
		return "…" + s[len(s)-n:]
	}
	return s
}
