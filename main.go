// Command cigar-log serves the cigar log API and its embedded React front end.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dead-alchemy/cigar-log/internal/api"
	"github.com/dead-alchemy/cigar-log/internal/store"
	"github.com/dead-alchemy/cigar-log/web"
)

func main() {
	addr := flag.String("addr", envOr("ADDR", ":8080"), "address to listen on")
	dbPath := flag.String("db", envOr("DB_PATH", "cigar-log.db"), "path to the SQLite database")
	backup := flag.String("backup", "", "write a copy of the database to this new file, then exit")
	flag.Parse()

	if err := run(*addr, *dbPath, *backup); err != nil {
		slog.Error("exiting", "err", err)
		os.Exit(1)
	}
}

func run(addr, dbPath, backup string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, dbPath)
	if err != nil {
		return err
	}
	defer st.Close()

	if backup != "" {
		return st.Backup(ctx, backup)
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           api.New(st, web.Files()),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}

	// ListenAndServe blocks, so it runs in a goroutine while we wait here for
	// either a server error or a shutdown signal.
	serverErr := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", addr, "db", dbPath)
		serverErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
