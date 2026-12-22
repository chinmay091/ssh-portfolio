package sshserver

import "sync"

// limiter bounds the number of concurrent sessions.
type limiter struct {
	mu  sync.Mutex
	n   int
	max int
}

func newLimiter(max int) *limiter { return &limiter{max: max} }

// try reserves a slot; false when the limit is reached.
func (l *limiter) try() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.n >= l.max {
		return false
	}
	l.n++
	return true
}

// done releases a slot.
func (l *limiter) done() {
	l.mu.Lock()
	l.n--
	l.mu.Unlock()
}

// count reports how many slots are taken.
func (l *limiter) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.n
}
