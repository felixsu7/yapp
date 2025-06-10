// Package routes provides the routes for the application, as well as a single New function returning a custom router with all of routes and middlewares registered.
package routes

import (
	"log/slog"
	"net/http"
	"yapp"
	"yapp/handler"
	"yapp/handler/ui"
)

func New(ctx *handler.Context) *handler.CustomRouter {
	r := handler.NewCustomRouter(ctx) //nolint:varnamelen

	r.UseErrorHandler(func(ctx *handler.Context, err error) {
		header := "An Error Occurred"
		description := err.Error()
		code := http.StatusInternalServerError

		page := ui.ErrorPage(header, description)

		ctx.W.WriteHeader(code)
		if rerr := page.Render(ctx.W); rerr != nil {
			slog.Error("unexpected error", slog.Any("rendering_error", rerr), slog.Any("handler_error", err))
		}
	})

	r.Use(handler.RequestLogger)
	r.Use(handler.ResponseLogger)

	// Catch-all 404 handler
	r.Handle("/", func(ctx *handler.Context) error {
		if ctx.R.URL.Path != "/" {
			return handler.ErrNotFound
		}

		return nil
	})

	r.Handle("GET /{$}", func(ctx *handler.Context) error {
		http.Redirect(ctx.W, ctx.R, "/home", http.StatusMovedPermanently)

		return nil
	})

	r.Handle("/favicon.ico", func(ctx *handler.Context) error {
		http.Redirect(ctx.W, ctx.R, "/public/favicon.ico", http.StatusMovedPermanently)

		return nil
	})

	r.Handle("GET /public/", func(ctx *handler.Context) error {
		http.ServeFileFS(ctx.W, ctx.R, yapp.PublicFiles(), ctx.R.URL.Path)

		return nil
	})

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
