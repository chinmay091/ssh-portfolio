package tests

import (
	"bytes"
	"net"
	"strings"
	"testing"
	"time"
)

// TestGuestAccessAnyUsername verifies that arbitrary usernames connect
// without a password or key and reach the portfolio.
func TestGuestAccessAnyUsername(t *testing.T) {
	addr, stop := startServer(t, 5)
	defer stop()

	for _, user := range []string{"chinmay091", "root", "visitor", "a.b+c"} {
		cl := dial(t, addr, user)
		var buf safeBuf
		sess, _ := ptySession(t, cl, &buf)
		if !expect(&buf, uiMarker, 10*time.Second) {
			t.Fatalf("user %q: welcome page not shown; got %q", user, trim(buf.String()))
		}
		_ = sess.Close()
		cl.Close()
	}
}

// TestPrompt drives the prompt over a live SSH pty and leaves with exit.
func TestPrompt(t *testing.T) {
	addr, stop := startServer(t, 2)
	defer stop()

	cl := dial(t, addr, "tester")
	defer cl.Close()
	var buf safeBuf
	sess, stdin := ptySession(t, cl, &buf)
	for _, step := range []struct{ keys, want string }{
		{"", "visitor@chinmay:~$"},
		{"projects\r", "expenseease"},
		{"via\t\r", "482,645"},
		{"contact\r", "chinmays0910@gmail.com"},
		{"nope\r", "unknown command"},
		{"exit\r", "Thanks for visiting"},
	} {
		_, _ = stdin.Write([]byte(step.keys))
		if !expect(&buf, step.want, 5*time.Second) {
			t.Fatalf("after %q: %q not shown; stream tail: %q", step.keys, step.want, tail(trim(buf.String())))
		}
	}
	if err := sess.Wait(); err != nil {
		t.Fatalf("session did not end cleanly after exit: %v", err)
	}
	if out := buf.String(); strings.Contains(out, "\r\r\n") || strings.Contains(strings.ReplaceAll(out, "\r\n", ""), "\n") {
		t.Error("line endings are wrong for a terminal")
	}
}

// TestResize verifies pages follow the window when it changes mid-session.
func TestResize(t *testing.T) {
	addr, stop := startServer(t, 1)
	defer stop()

	cl := dial(t, addr, "tester")
	defer cl.Close()
	var buf safeBuf
	sess, stdin := ptySession(t, cl, &buf) // 100 columns
	const wrapped = "LangChain,\r\n"       // where the skills page breaks at 60 columns
	_, _ = stdin.Write([]byte("skills\r"))
	if !expect(&buf, "Grafana", 5*time.Second) || strings.Contains(buf.String(), wrapped) {
		t.Fatalf("unexpected page at 100 columns: %q", tail(trim(buf.String())))
	}
	if err := sess.WindowChange(30, 60); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	_, _ = stdin.Write([]byte("skills\r"))
	if !expect(&buf, wrapped, 5*time.Second) {
		t.Errorf("page not rewrapped at 60 columns: %q", tail(trim(buf.String())))
	}
}

// output runs `ssh host <cmd>` without a terminal, as in a script or pipe.
func output(t *testing.T, addr, cmd string) (stdout, stderr string, err error) {
	t.Helper()
	cl := dial(t, addr, "script")
	defer cl.Close()
	sess, err := cl.NewSession()
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	var o, e bytes.Buffer
	sess.Stdout, sess.Stderr = &o, &e
	err = sess.Run(cmd)
	return o.String(), e.String(), err
}

// TestDirectCommands verifies `ssh host projects` prints clean text that
// can be piped, and nothing else.
func TestDirectCommands(t *testing.T) {
	addr, stop := startServer(t, 1)
	defer stop()

	for cmd, want := range map[string]string{
		"projects": "viaggio", "projects symlinks": "SHA-256", "resume": "Prodyt", "help": "contact",
	} {
		out, errOut, err := output(t, addr, cmd)
		if err != nil || errOut != "" {
			t.Fatalf("%q: err %v, stderr %q", cmd, err, errOut)
		}
		if !strings.Contains(out, want) || strings.ContainsAny(out, "\x1b\r") {
			t.Errorf("%q: unexpected output %q", cmd, tail(trim(out)))
		}
	}
}

// TestListensOnConfiguredAddress guards against the listen address being
// dropped, which makes the server come up on a random port.
func TestListensOnConfiguredAddress(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	want := ln.Addr().String()
	ln.Close()

	got, stop := startServerOn(t, want, 1)
	defer stop()
	if got != want {
		t.Errorf("listening on %s, want %s", got, want)
	}
}

// TestGracefulDisconnect verifies a dropped visitor does not affect the
// server: new connections keep working afterwards.
func TestGracefulDisconnect(t *testing.T) {
	addr, stop := startServer(t, 3)
	defer stop()

	cl := dial(t, addr, "flaky")
	var buf safeBuf
	_, _ = ptySession(t, cl, &buf)
	if !expect(&buf, uiMarker, 10*time.Second) {
		t.Fatal("welcome page not shown")
	}
	cl.Close() // abrupt disconnect
	time.Sleep(200 * time.Millisecond)

	cl2 := dial(t, addr, "next")
	defer cl2.Close()
	var buf2 safeBuf
	_, _ = ptySession(t, cl2, &buf2)
	if !expect(&buf2, uiMarker, 10*time.Second) {
		t.Fatal("server did not recover after disconnect")
	}
}
