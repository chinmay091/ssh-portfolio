// Package health provides a loopback-only health-check endpoint for
// operational checks (systemd restart-on-failure, docker healthcheck).
package health

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"time"
)

// Health serves GET /healthz on a loopback address.
type Health struct {
	addr      string
	srv       *http.Server
	listener  net.Listener
	active    func() int
	startedAt time.Time
}

// New builds a Health server. active reports the number of live sessions.
func New(addr string, active func() int) *Health {
	h := &Health{addr: addr, active: active, startedAt: time.Now()}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.handle)
	h.srv = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return h
}

// Listen binds the listener and starts serving in the background.
// It returns the bound address (useful with an ephemeral port in tests).
func (h *Health) Listen() (net.Addr, error) {
	ln, err := net.Listen("tcp", h.addr)
	if err != nil {
		return nil, err
	}
	h.listener = ln
	go func() { _ = h.srv.Serve(ln) }()
	return ln.Addr(), nil
}

// Shutdown stops the health server.
func (h *Health) Shutdown(ctx context.Context) error {
	return h.srv.Shutdown(ctx)
}

type status struct {
	Status         string  `json:"status"`
	ActiveSessions int     `json:"active_sessions"`
	UptimeSeconds  float64 `json:"uptime_seconds"`
}

func (h *Health) handle(w http.ResponseWriter, _ *http.Request) {
	resp := status{
		Status:         "ok",
		ActiveSessions: h.active(),
		UptimeSeconds:  time.Since(h.startedAt).Seconds(),
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
