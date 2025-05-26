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

	"github.com/ilyakaznacheev/cleanenv"
	"yapp/router"
)

type config struct {
	Addr string `env:"YAPP_ADDR" env-default:":8080" yaml:"addr"`
}

func ensureDirectories(dirs ...string) {
	for _, dir := range dirs {
		if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
			panic(err)
		}
	}
}

func main() {
	var cfg config

	err := cleanenv.ReadConfig("config.yml", &cfg)
	if err != nil {
		panic(err)
	}

	ensureDirectories("data", "data/users", "data/posts")

	server := &http.Server{
		Addr:              cfg.Addr,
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
				panic("graceful shutdown timed out.. forcing exit.")
			}
		}()

		// Trigger graceful shutdown
		err := server.Shutdown(shutdownCtx)
		if err != nil {
			panic(err)
		}

		serverStopCtx()
	}()

	slog.Info("listening on " + server.Addr)

	err = server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		panic(err)
	}

	<-serverCtx.Done()
	slog.Info("server shut down.")
}
