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

	r.UseErrorHandler(errorHandler)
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
		http.Redirect(ctx.W, ctx.R, handler.RouteIndex, http.StatusMovedPermanently)

		return nil
	})

	r.Handle(handler.RouteOldFavicon, func(ctx *handler.Context) error {
		http.Redirect(ctx.W, ctx.R, handler.RouteNewFavicon, http.StatusMovedPermanently)

		return nil
	})

	publicFS := yapp.PublicFiles()

	r.Get(handler.RoutePublicDir, func(ctx *handler.Context) error {
		ctx.W.Header().Set("Cache-Control", "max-age=604800, immutable")
		http.ServeFileFS(ctx.W, ctx.R, publicFS, ctx.R.URL.Path)

		return nil
	})

	r.Use(handler.SessionLoader)

	r.Get(handler.RouteHome, HomePage)
	r.Get(handler.RouteRegister, RegisterPage)
	r.Get(handler.RouteLogin, LoginPage)

	r.Post(handler.RouteRegister, RegisterSubmit)
	r.Post(handler.RouteLogin, LoginSubmit)
	r.Post(handler.RouteLogout, Logout)

	r.Get(handler.RouteViewPost, ViewPost)
	r.Get(handler.RouteNewPost, ViewNewPost)
	r.Get(handler.RoutePostList, ViewPostList)
	r.Post(handler.RoutePost, PostPost)

	return r
}

func errorHandler(ctx *handler.Context, err error) {
	header := "An Error Occurred"
	description := err.Error()
	code := http.StatusInternalServerError

	page := ui.ErrorPage(header, description)

	ctx.W.WriteHeader(code)
	if rerr := page.Render(ctx.W); rerr != nil {
		slog.Error("unexpected error", slog.Any("rendering_error", rerr), slog.Any("handler_error", err))
	}
}
