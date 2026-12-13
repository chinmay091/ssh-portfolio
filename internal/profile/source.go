package profile

import (
	"context"
	"log/slog"
)

// Source resolves the profile for a session. When an HTTP source is
// configured it is tried first (live data); on any failure the local file
// source is used as the fallback, so visitors always get a portfolio.
type Source struct {
	http *HTTPSource
	file *FileSource
	log  *slog.Logger
}

// NewSource wires the sources. http may be nil for file-only mode.
func NewSource(http *HTTPSource, file *FileSource, log *slog.Logger) *Source {
	if log == nil {
		log = slog.Default()
	}
	return &Source{http: http, file: file, log: log}
}

// Load fetches the latest profile for a new session.
func (s *Source) Load(ctx context.Context) (*Profile, error) {
	if s.http != nil {
		p, err := s.http.Load(ctx)
		if err == nil {
			return p, nil
		}
		s.log.Warn("profile: HTTP source unavailable, falling back to local file", "error", err)
	}
	return s.file.Load(ctx)
}
