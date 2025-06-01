package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"yapp/config"
	"yapp/handler"
	"yapp/logger"
	"yapp/router"
	"yapp/storage"
)

type Server struct {
	Config     *config.Config
	Storage    *storage.Storage
	Log        *slog.Logger
	HTTPServer *http.Server
}

func New(cfg *config.Config) (*Server, error) {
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

	ctx := handler.NewContext(server.Storage, server.Log)

	r := router.New(ctx)

	server.HTTPServer = &http.Server{
		Addr:              cfg.Server.Address,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return server, nil
}

func (s *Server) Run() error {
	s.Log.Info("listening on " + s.HTTPServer.Addr)

	err := s.HTTPServer.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	s.Log.Info("server shut down.")

	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	httpErr := s.HTTPServer.Shutdown(ctx)
	dbErr := s.Storage.Close()

	if httpErr != nil || dbErr != nil {
		return errors.Join(dbErr, httpErr)
	}

	return nil
}
