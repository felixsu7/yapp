package main

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"yapp/config"
	"yapp/server"
)

func main() {
	cfg, err := config.Load()
	must(err)

	ensureDirectories("data")

	server, err := server.New(cfg)
	must(err)

	slog.SetDefault(server.Log)

	serverCtx := setupGracefulShutdown(server)
	err = server.Run()
	<-serverCtx.Done()
	must(err)
}

func setupGracefulShutdown(server *server.Server) context.Context {
	serverCtx, serverStopCtx := context.WithCancel(context.Background())
	quitSig := make(chan os.Signal, 1)

	signal.Notify(quitSig, syscall.SIGTERM, os.Interrupt)

	go func() {
		<-quitSig

		shutdownCtx, shutdownStopCtx := context.WithTimeout(serverCtx, 15*time.Second)

		go func() {
			<-shutdownCtx.Done()

			if errors.Is(shutdownCtx.Err(), context.DeadlineExceeded) {
				panic("graceful shutdown timed out.. forcing exit.")
			}
		}()

		// Trigger graceful shutdown
		err := server.Shutdown(shutdownCtx)
		if err != nil {
			panic(err)
		}

		shutdownStopCtx()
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
