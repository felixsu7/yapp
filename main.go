package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"yapp/router"
)

func main() {
	slog.Info("starting server...")

	server := &http.Server{
		Addr:              ":8080",
		Handler:           router.New(),
		ReadHeaderTimeout: 5 * time.Second,
	}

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
				fatal(errors.New("graceful shutdown timed out.. forcing exit."))
			}
		}()

		// Trigger graceful shutdown
		err := server.Shutdown(shutdownCtx)
		if err != nil {
			fatal(err)
		}

		serverStopCtx()
	}()

	err := server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		fatal(err)
	}

	<-serverCtx.Done()
	slog.Info("server shut down.")
}

func fatal(err error) {
	slog.Error("", slog.Any("error", err))
	os.Exit(1)
}
