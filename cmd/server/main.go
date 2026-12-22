// Command server runs the public SSH portfolio: a small, read-only set of
// commands reachable with any SSH client.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chinmay091/ssh-portfolio/internal/config"
	"github.com/chinmay091/ssh-portfolio/internal/health"
	"github.com/chinmay091/ssh-portfolio/internal/logging"
	"github.com/chinmay091/ssh-portfolio/internal/profile"
	"github.com/chinmay091/ssh-portfolio/internal/sshserver"
)

// profileWait caps how long a new session waits for profile data.
const profileWait = 15 * time.Second

// shutdownWait caps how long shutdown may take.
const shutdownWait = 10 * time.Second

func main() {
	if err := run(); err != nil {
		log.Fatalf("ssh-portfolio: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	logger := logging.New(cfg.LogLevel, cfg.LogFormat)

	// Profile data source: HTTP (live) with local file fallback.
	fileSrc := &profile.FileSource{Path: cfg.ProfileFile}
	var httpSrc *profile.HTTPSource
	if cfg.ProfileURL != "" {
		httpSrc = profile.NewHTTPSource(cfg.ProfileURL, cfg.ProfileTimeout, cfg.ProfileCacheTTL)
	}
	src := profile.NewSource(httpSrc, fileSrc, logger)

	// Preflight: surface an unreachable/broken source at boot (a
	// per-session fallback still applies, so this only warns).
	if _, err := src.Load(context.Background()); err != nil {
		logger.Warn("profile: startup preflight failed (sessions will retry)", "error", err)
	}

	srv, err := sshserver.Build(sshserver.Options{
		Addr:          cfg.SSHAddr,
		HostKeyPath:   cfg.HostKeyPath,
		IdleTimeout:   cfg.IdleTimeout,
		MaxTimeout:    cfg.MaxSessionTimeout,
		MaxSessions:   cfg.MaxSessions,
		ProfileSource: src,
		ProfileWait:   profileWait,
		Logger:        logger,
	})
	if err != nil {
		return fmt.Errorf("building ssh server: %w", err)
	}

	sshAddr, err := srv.Listen()
	if err != nil {
		return fmt.Errorf("listening for ssh: %w", err)
	}
	logger.Info("ssh: listening", "addr", sshAddr.String())

	h := health.New(cfg.HealthAddr, srv.ActiveSessions)
	healthAddr, err := h.Listen()
	if err != nil {
		return fmt.Errorf("listening for health: %w", err)
	}
	logger.Info("health: listening", "addr", healthAddr.String())

	// Wait for a termination signal, then shut down gracefully.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if httpSrc != nil && cfg.ProfileRefresh > 0 {
		go httpSrc.KeepFresh(ctx, cfg.ProfileRefresh, logger)
	}
	<-ctx.Done()
	logger.Info("shutdown: signal received, draining connections")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownWait)
	defer cancel()
	if err := h.Shutdown(shutdownCtx); err != nil {
		logger.Warn("shutdown: health server", "error", err)
	}
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Warn("shutdown: ssh server", "error", err)
	}
	logger.Info("shutdown: complete")
	return nil
}
