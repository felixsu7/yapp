package main

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"yapp/config"
	"yapp/database"
	"yapp/logger"
	"yapp/router"
)

func main() {
	cfg, err := config.Load()
	must(err)

	logger, err := logger.New(cfg.Logger.Level, cfg.Logger.File)
	must(err)

	slog.SetDefault(logger)

	ensureDirectories("data")

	db, err := database.New(cfg.Database.Driver, cfg.Database.Source)
	must(err)

	server := &http.Server{
		Addr:              cfg.Server.Address,
		Handler:           router.New(db),
		ReadHeaderTimeout: 5 * time.Second,
	}

	slog.Info("listening on " + server.Addr)
	serverCtx := setupGracefulShutdown(server)

	err = server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		panic(err)
	}

	<-serverCtx.Done()

	must(db.Close())

	slog.Info("server shut down.")
}

func setupGracefulShutdown(server *http.Server) context.Context {
	serverCtx, serverStopCtx := context.WithCancel(context.Background())
	quitSig := make(chan os.Signal, 1)

	signal.Notify(quitSig, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	go func() {
		<-quitSig

		// Shutdown signal with grace period of 30 seconds
		shutdownCtx, _ := context.WithTimeout(serverCtx, 15*time.Second)

		go func() {
			<-shutdownCtx.Done()

			if errors.Is(shutdownCtx.Err(), context.DeadlineExceeded) {
				panic("graceful shutdown timed out.. forcing exit.")
			}
		}()

		// Trigger graceful shutdown
		must(server.Shutdown(shutdownCtx))

		serverStopCtx()
	}()

	return serverCtx
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func ensureDirectories(dirs ...string) {
	for _, dir := range dirs {
		if err := os.Mkdir(dir, 0o750); err != nil && !errors.Is(err, fs.ErrExist) {
			panic(err)
		}
	}
}
