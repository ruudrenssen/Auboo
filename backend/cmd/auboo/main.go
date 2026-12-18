// Command auboo runs the Auboo audiobook service.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/ruudrenssen/auboo/backend/internal/api"
	"github.com/ruudrenssen/auboo/backend/internal/config"
	"github.com/ruudrenssen/auboo/backend/internal/cover"
	"github.com/ruudrenssen/auboo/backend/internal/importer"
	"github.com/ruudrenssen/auboo/backend/internal/library"
	"github.com/ruudrenssen/auboo/backend/internal/probe"
	"github.com/ruudrenssen/auboo/backend/internal/store"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if len(os.Args) > 1 {
		if err := command(os.Args[1:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "auboo:", err)
			os.Exit(1)
		}
		return
	}
	if err := run(log); err != nil {
		log.Error("service stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.FromEnv(nil)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return err
	}
	// A missing audiobook folder is created, so a new install starts with an
	// empty one instead of failing every Scan. A read-only mount only warns.
	if _, err := os.Stat(cfg.LibraryDir); errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(cfg.LibraryDir, 0o755); err != nil {
			log.Warn("audiobook folder is missing and can't be created", "dir", cfg.LibraryDir, "err", err)
		} else {
			log.Info("created the audiobook folder", "dir", cfg.LibraryDir)
		}
	}
	db, err := store.Open(filepath.Join(cfg.DataDir, "auboo.db"))
	if err != nil {
		return err
	}
	defer db.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	scanner := &library.Scanner{Root: cfg.LibraryDir, Prober: probe.FFprobe{}, Cache: db, Sink: db, Unlisted: db, Log: log}
	go scanner.Run(ctx, cfg.ScanInterval)
	go dropExpiredSessions(ctx, db, log)

	var imports *importer.Importer
	if cfg.MetubeURL != "" {
		imports = &importer.Importer{
			Metube: &importer.Client{Base: cfg.MetubeURL}, Titles: &importer.OEmbed{}, Store: db, Root: cfg.LibraryDir,
			Scan: scanner.ScanLibrary, Scanning: scanner.IsScanning, Log: log,
		}
		go imports.Run(ctx)
		log.Info("youtube import on", "metube", cfg.MetubeURL)
	}

	handler := (&api.Server{
		Version: version, Log: log, Store: db, Scanner: scanner, Ctx: ctx,
		Covers:     &cover.Cache{Dir: filepath.Join(cfg.DataDir, "covers")},
		Transcoder: api.NewTranscoder(runtime.NumCPU()),
		Importer:   imports,
	}).Handler()
	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		// No WriteTimeout: streams and downloads can run for hours.
	}

	errc := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Listen, "library", cfg.LibraryDir, "data", cfg.DataDir, "version", version)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

// dropExpiredSessions removes expired Sessions and Pairing requests once an hour.
func dropExpiredSessions(ctx context.Context, db *store.Store, log *slog.Logger) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		if err := db.DeleteExpiredSessions(ctx, time.Now()); err != nil && ctx.Err() == nil {
			log.Error("drop expired sessions", "err", err)
		}
		if err := db.DeleteExpiredPairings(ctx, time.Now()); err != nil && ctx.Err() == nil {
			log.Error("drop expired pairing requests", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
