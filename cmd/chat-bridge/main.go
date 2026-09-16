// Command chat-bridge runs the unified chat HTTP API with the registered platform adapters.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"gimhq/chat-bridge/internal/adapter"
	"gimhq/chat-bridge/internal/adapters/matrix"
	"gimhq/chat-bridge/internal/adapters/remote"
	"gimhq/chat-bridge/internal/adapters/telegram"
	"gimhq/chat-bridge/internal/adapters/whatsapp"
	"gimhq/chat-bridge/internal/config"
	"gimhq/chat-bridge/internal/core"
	"gimhq/chat-bridge/internal/logging"
	"gimhq/chat-bridge/internal/media"
	"gimhq/chat-bridge/internal/server"
	"gimhq/chat-bridge/internal/store"
	"gimhq/chat-bridge/internal/webui"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

// extraAdapters are appended by build-tagged files (adapters_<tag>.go); a constructor returns nil
// when its adapter is disabled by config.
var extraAdapters []func(*slog.Logger, config.Config) adapter.Adapter

func main() {
	if err := run(); err != nil {
		slog.Error("bridge exited", "err", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "", "config file (default: $CHATBRIDGE_CONFIG, then chat-bridge.yaml in the root directory if present)")
	rootDir := flag.String("root", "", "root directory for chat-bridge.yaml and data/ (default: $CHATBRIDGE_ROOT_DIR, then $LODE_DIR, then the working directory)")
	flag.Parse()
	cfg, err := config.Load(*configPath, *rootDir)
	if err != nil {
		return err
	}
	for _, dir := range []string{cfg.Storage.DataDir, filepath.Dir(cfg.DBPath()), cfg.TempDir()} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return fmt.Errorf("data dir: %w", err)
		}
	}
	// Libraries that create temp files (connector media, downloads) keep them inside the data dir.
	for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
		_ = os.Setenv(key, cfg.TempDir())
	}
	log, closeLog := logging.New(logging.Options{Level: cfg.Log.Level, File: cfg.Log.File, MaxSizeMB: cfg.Log.MaxSizeMB, MaxFiles: cfg.Log.MaxFiles})
	defer func() { _ = closeLog() }()
	slog.SetDefault(log)
	log.Info("starting chat-bridge", "version", version, "root_dir", cfg.RootDir, "config", cfg.Source, "data_dir", cfg.Storage.DataDir, "log_file", cfg.Log.File)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, cfg.DBPath())
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()

	blobs, err := media.Open(cfg.MediaDir(), cfg.TempDir())
	if err != nil {
		return err
	}

	c := core.New(core.Options{
		Store: st, Blobs: blobs, DataDir: cfg.Storage.DataDir, Version: version, Logger: log,
		Media:           core.MediaPolicy{AutoDownload: cfg.Media.AutoDownload, MaxBytes: cfg.Media.AutoDownloadMaxMB << 20},
		EventRetention:  time.Duration(cfg.Events.RetentionDays) * 24 * time.Hour,
		PressTimeout:    time.Duration(cfg.Events.PressTimeoutS) * time.Second,
		AutoLinkByPhone: cfg.Persons.AutoLinkByPhone,
	})
	c.Register(whatsapp.New(log.With("adapter", "whatsapp")))
	c.Register(telegram.New(log.With("adapter", "telegram"), telegram.Defaults{AppID: cfg.Adapters.Telegram.APIID, AppHash: cfg.Adapters.Telegram.APIHash}))
	c.Register(matrix.New(log.With("adapter", "matrix")))
	for _, extra := range extraAdapters {
		if a := extra(log, cfg); a != nil {
			c.Register(a)
		}
	}
	if err := c.Start(ctx); err != nil {
		return err
	}
	defer c.Stop(context.Background())

	var hub http.Handler
	if cfg.Server.AdapterToken != "" {
		hub = remote.NewHub(c, cfg.Server.AdapterToken, cfg.Server.PublicURL, log.With("component", "adapter-hub"))
		log.Info("remote adapters enabled", "path", "/adapter/v1")
	}
	srv := &http.Server{
		Addr: cfg.Server.Addr,
		Handler: server.New(server.Options{
			Core: c, Token: cfg.Server.Token, Version: version, MaxUploadBytes: cfg.Media.MaxUploadMB << 20, Logger: log, AdapterHub: hub,
			UI: webui.FS(),
		}),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ln, err := net.Listen("tcp", cfg.Server.Addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	errCh := make(chan error, 1)
	go func() {
		log.Info("http listening", "addr", ln.Addr().String())
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	// Under lode with readiness = "state" this commits the version; a no-op otherwise.
	c.SupervisorReady()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
