package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"yapp/config"
	"yapp/handler"
	"yapp/logger"
	"yapp/router"
	"yapp/storage"
)

type Server struct {
	Config     config.Config
	Storage    *storage.Storage
	Log        *slog.Logger
	Router     *chi.Mux
	HTTPServer *http.Server
}

func New(cfg config.Config) (*Server, error) {
	server := new(Server)
	server.Config = cfg

	l, err := logger.New(cfg.Logger.Level, cfg.Logger.File)
	if err != nil {
		return nil, err
	}
	server.Log = l

	storage, err := storage.New(cfg.Database.Driver, cfg.Database.Source)
	if err != nil {
		return nil, err
	}
	server.Storage = storage

	r := router.New(l, server.HandlerWrapper())

	server.HTTPServer = &http.Server{
		Addr:              cfg.Server.Address,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return server, nil
}

func (s *Server) Run() error {
	s.Log.Info("listening on " + s.HTTPServer.Addr)
	serverCtx := setupGracefulShutdown(s.HTTPServer)

	err := s.HTTPServer.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	<-serverCtx.Done()

	err = s.Storage.Close()
	if err != nil {
		return err
	}

	s.Log.Info("server shut down.")

	return nil
}

func (s *Server) HandlerWrapper() handler.HandlerWrapperFunc {
	return func(hf handler.CustomHandlerFunc) http.HandlerFunc {
		ch := handler.CustomHandler{
			Fn: hf,
			S:  s.Storage,
		}

		return ch.ServeHTTP
	}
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
		err := server.Shutdown(shutdownCtx)
		if err != nil {
			panic(err)
		}

		serverStopCtx()
	}()

	return serverCtx
}
