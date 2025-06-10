// Package routes provides the routes for the application, as well as a single New function returning a custom router with all of routes and middlewares registered.
package routes

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"yapp/handler"
)

func New(ctx *handler.Context) *handler.CustomRouter {
	r := handler.NewCustomRouter(ctx) //nolint:varnamelen

	r.Use(handler.RequestLogger)
	r.Use(handler.ResponseLogger)

	// Catch-all 404 handler
	r.Handle("/", func(ctx *handler.Context) error {
		if ctx.R.URL.Path != "/" {
			return handler.ErrNotFound
		}

		return nil
	})

	r.Handle("/favicon.ico", func(ctx *handler.Context) error {
		ctx.W.WriteHeader(http.StatusNotFound)
		if _, err := ctx.W.Write(nil); err != nil {
			slog.Error("unexpected error", slog.Any("error", err))
		}

		return nil
	})

	r.Handle("GET /{$}", func(ctx *handler.Context) error {
		http.Redirect(ctx.W, ctx.R, "/home", http.StatusMovedPermanently)

		return nil
	})

	workDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	filesDir := filepath.Join(workDir, ctx.Store.Config.Server.PublicDir)
	fileServer, err := FileServer(filesDir)
	if err != nil {
		panic(err)
	}
	r.Handle("GET /public/", fileServer)

	r.Use(handler.SessionLoader)

	r.Handle("GET /home", HomePage)
	r.Handle("GET /register", RegisterPage)
	r.Handle("GET /login", LoginPage)

	r.Handle("POST /register", RegisterSubmit)
	r.Handle("POST /login", LoginSubmit)
	r.Handle("POST /logout", Logout)

	r.Handle("GET /post/{id}", ViewPost)
	r.Handle("GET /makepost", ViewMakePost)
	r.Handle("GET /postlist", ViewPostList)
	r.Handle("POST /post", PostPost)

	return r
}
