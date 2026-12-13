package tests

import (
	"testing"
	"time"
)

// TestGuestAccessAnyUsername verifies that arbitrary usernames connect
// without a password or key and reach the portfolio UI.
func TestGuestAccessAnyUsername(t *testing.T) {
	addr, stop := startServer(t, 5)
	defer stop()

	for _, user := range []string{"chinmay091", "root", "visitor", "a.b+c"} {
		cl := dial(t, addr, user)
		var buf safeBuf
		sess, _ := ptySession(t, cl, &buf)
		if !expect(&buf, uiMarker, 10*time.Second) {
			t.Fatalf("user %q: UI not shown; got %q", user, trim(buf.String()))
		}
		_ = sess.Close()
		cl.Close()
	}
}

// TestInteractiveNavigation drives the UI over a live SSH pty:
// number shortcuts, back, and quit.
func TestInteractiveNavigation(t *testing.T) {
	addr, stop := startServer(t, 2)
	defer stop()

	cl := dial(t, addr, "tester")
	var buf safeBuf
	sess, stdin := ptySession(t, cl, &buf)
	if !expect(&buf, "About Me", 10*time.Second) {
		t.Fatalf("home menu not shown; got %q", trim(buf.String()))
	}

	// 1 -> About Me
	_, _ = stdin.Write([]byte("1"))
	if !expect(&buf, "OPEN_TO_WORK", 5*time.Second) {
		t.Fatal("About section not shown")
	}
	// 7 -> Contact
	_, _ = stdin.Write([]byte("7"))
	if !expect(&buf, "chinmays0910@gmail.com", 5*time.Second) {
		t.Fatal("Contact section not shown")
	}
	// 3 -> Projects, enter -> first project detail
	_, _ = stdin.Write([]byte("3"))
	if !expect(&buf, "Enter for details", 5*time.Second) {
		t.Fatal("Projects list not shown")
	}
	_, _ = stdin.Write([]byte("\r"))
	if !expect(&buf, "Technical Architecture", 5*time.Second) {
		t.Fatal("project detail not shown")
	}
	// back to list, back to home, then quit
	_, _ = stdin.Write([]byte("bbq"))
	if !expect(&buf, "Thanks for visiting", 5*time.Second) {
		t.Fatalf("farewell message not shown; stream tail: %q", tail(trim(buf.String())))
	}
	// A clean quit ends the session with exit status 0.
	if err := sess.Wait(); err != nil {
		t.Fatalf("session did not end cleanly after quit: %v", err)
	}
	cl.Close()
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
		t.Fatal("UI not shown")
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
