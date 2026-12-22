package profile

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// maxProfileBytes caps a profile document at 1 MiB; anything larger is
// treated as a malformed response.
const maxProfileBytes = 1 << 20

// HTTPSource fetches the profile from an HTTPS endpoint with a bounded
// timeout and a short-lived in-memory cache so bursts of new sessions do
// not hammer the upstream site.
type HTTPSource struct {
	url      string
	client   *http.Client
	cacheTTL time.Duration

	mu       sync.Mutex
	cached   *Profile
	cachedAt time.Time
}

// NewHTTPSource builds an HTTPSource. timeout bounds each fetch.
func NewHTTPSource(url string, timeout, cacheTTL time.Duration) *HTTPSource {
	return &HTTPSource{
		url:      url,
		client:   &http.Client{Timeout: timeout},
		cacheTTL: cacheTTL,
	}
}

// Load returns the cached profile when it is still fresh, otherwise
// fetches a new one.
func (h *HTTPSource) Load(ctx context.Context) (*Profile, error) {
	h.mu.Lock()
	if h.cached != nil && time.Since(h.cachedAt) < h.cacheTTL {
		p := h.cached
		h.mu.Unlock()
		return p, nil
	}
	h.mu.Unlock()
	return h.fetch(ctx)
}

// KeepFresh fetches the profile at every interval until ctx ends, so that
// visitors don't wait for the upstream site. The regular traffic also stops
// hosts that suspend quiet services from suspending this one.
func (h *HTTPSource) KeepFresh(ctx context.Context, interval time.Duration, log *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := h.fetch(ctx); err != nil && ctx.Err() == nil {
				log.Warn("profile: background refresh failed", "error", err)
			}
		}
	}
}

// fetch downloads the profile and caches it.
func (h *HTTPSource) fetch(ctx context.Context) (*Profile, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.url, nil)
	if err != nil {
		return nil, fmt.Errorf("profile: %w", err)
	}
	req.Header.Set("User-Agent", "ssh-portfolio/1.0")
	resp, err := h.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("profile: fetching %s: %w", h.url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("profile: %s returned %s", h.url, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxProfileBytes))
	if err != nil {
		return nil, fmt.Errorf("profile: reading %s: %w", h.url, err)
	}
	p, err := Parse(data)
	if err != nil {
		return nil, err
	}

	h.mu.Lock()
	h.cached, h.cachedAt = p, time.Now()
	h.mu.Unlock()
	return p, nil
}
