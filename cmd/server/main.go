package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"yapp"
	"yapp/handler"
	"yapp/service"
	"yapp/service/datalayer"

	"github.com/lmittmann/tint"
	_ "github.com/mattn/go-sqlite3"
)

// No need to abstruct this into many smaller functions.
//
//nolint:funlen
func main() {
	configFilename, _ := os.LookupEnv("YAPP_CONFIG")
	config, err := yapp.LoadConfig(configFilename)
	must(err)

	logger, err := newLogger(config.Logger.Level, config.Logger.File)
	must(err)
	slog.SetDefault(logger)

	// db, err := sql.Open(config.Database.Driver, config.Database.Source)
	// must(err)
	//
	// times, err := migrate.Exec(db, config.Database.Driver, yapp.Migrations(), migrate.Up)
	// must(err)
	// slog.Info("Applied migrations!", slog.Int("migrations", times))
	// must(db.Ping())

	// TODO TEMPORARY
	var user *datalayer.InMemUserDataLayer
	if file, err := os.Open("users.json"); err == nil {
		user, err = datalayer.NewInMemUserDataLayerFromJSON(file)
		if err != nil {
			panic(err)
		}
		file.Close()
	} else {
		user = datalayer.NewInMemUserDataLayer()
	}

	var session *datalayer.InMemSessionDataLayer
	if file, err := os.Open("sessions.json"); err == nil {
		session, err = datalayer.NewInMemSessionDataLayerFromJSON(file)
		if err != nil {
			panic(err)
		}
		file.Close()
	} else {
		session = datalayer.NewInMemSessionDataLayer()
	}

	var post *datalayer.InMemPostDataLayer
	if file, err := os.Open("posts.json"); err == nil {
		post, err = datalayer.NewInMemPostDataLayerFromJSON(file)
		if err != nil {
			panic(err)
		}
		file.Close()
	} else {
		post = datalayer.NewInMemPostDataLayer()
	}

	services := &service.Services{
		User:    service.NewUserService(user, config),
		Session: service.NewSessionService(session, config),
		Post:    service.NewPostService(post, config),
		Board:   service.NewBoardService(datalayer.NewInMemBoardDataLayer(), config),
		Config:  config,
	}

	mux := http.NewServeMux()
	handler.Install(mux, services)

	httpServer := &http.Server{
		Addr:              config.Server.Address,
		Handler:           mux,
		ReadHeaderTimeout: config.Server.ReadHeaderTimeout,
	}

	quitSig := make(chan os.Signal, 1)
	signal.Notify(quitSig, syscall.SIGTERM, os.Interrupt)

	serverCtx, serverStopCtx := context.WithCancel(context.Background())
	// Graceful shutdown.
	go func() {
		<-quitSig

		shutdownCtx, shutdownStopCtx := context.WithTimeout(
			serverCtx,
			config.Server.GracefulShutdown,
		)

		go func() {
			<-shutdownCtx.Done()

			if errors.Is(shutdownCtx.Err(), context.DeadlineExceeded) {
				panic("graceful shutdown timed out.. forcing exit.")
			}
		}()

		dbErr := services.Close()
		httpErr := httpServer.Shutdown(shutdownCtx)

		if dbErr != nil || httpErr != nil {
			panic(errors.Join(dbErr, httpErr))
		}

		serverStopCtx()
		shutdownStopCtx()
	}()

	logger.Info("listening on " + httpServer.Addr)

	err = httpServer.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		panic(err)
	}

	<-serverCtx.Done()
	if file, err := os.OpenFile("users.json", os.O_WRONLY|os.O_CREATE, 0o600); err == nil {
		err := user.Save(file)
		if err != nil {
			panic(err)
		}
		file.Close()
	} else {
		panic(err)
	}

	if file, err := os.OpenFile("sessions.json", os.O_WRONLY|os.O_CREATE, 0o600); err == nil {
		err := session.Save(file)
		if err != nil {
			panic(err)
		}
		file.Close()
	} else {
		panic(err)
	}

	if file, err := os.OpenFile("posts.json", os.O_WRONLY|os.O_CREATE, 0o600); err == nil {
		err := post.Save(file)
		if err != nil {
			panic(err)
		}
		file.Close()
	} else {
		panic(err)
	}

	logger.Info("server shut down.")
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func newLogger(level, file string) (*slog.Logger, error) {
	var logFile io.WriteCloser

	if file == "" {
		logFile = os.Stdout
	} else {
		// Memory leak.
		f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec,mnd
		if err != nil {
			return nil, err
		}

		logFile = f
	}

	var leveler slog.Leveler

	switch strings.ToLower(level) {
	case "info":
		leveler = slog.LevelInfo
	case "debug":
		leveler = slog.LevelDebug
	case "warn":
		leveler = slog.LevelWarn
	case "error":
		leveler = slog.LevelError
	default:
		return nil, fmt.Errorf("unknown logging level: %s", level) //nolint:err113
	}

	var handler slog.Handler

	if strings.HasSuffix(file, ".json") {
		handler = slog.NewJSONHandler(logFile, &slog.HandlerOptions{
			AddSource: true,
			Level:     leveler,
		})
	} else {
		handler = tint.NewHandler(logFile, &tint.Options{
			AddSource: true,
			Level:     leveler,
			NoColor:   file != "",
		})
	}

	l := slog.New(handler)

	return l, nil
}
