// Package routes provides the routes for the application, as well as a single New function returning a custom router with all of routes and middlewares registered.
package routes

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"yapp"
	"yapp/handler"
	"yapp/handler/ui"
	"yapp/store"
)

func New(ctx *handler.Context) *handler.CustomRouter {
	r := handler.NewCustomRouter(ctx) //nolint:varnamelen

	r.UseErrorHandler(errorHandler)
	r.Use(handler.Logger)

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
	r.Get(handler.RoutePostList, ViewPostList)
	r.Get(handler.RoutePostList+"/{index}", ViewPostList)

	r.Get(handler.RouteNewPost, ViewNewPost)
	r.Post(handler.RoutePost, PostPost)

	return r
}

func errorHandler(ctx *handler.Context, err error) {
	description := fmt.Sprintf("unexpected error: %s", err.Error())
	code := http.StatusInternalServerError

	if errors.Is(err, handler.ErrSessionNotLoaded) || errors.Is(err, handler.ErrNotLoggedIn) {
		description = "This action requires logging in."
		code = http.StatusUnauthorized
	}

	if errors.Is(err, ErrMalformedPageIndex) || errors.Is(err, store.ErrMalformedPostID) {
		description = "Malformed input(s), this could be a bug!"
		code = http.StatusBadRequest
	}

	if errors.Is(err, ErrAlreadyLoggedIn) {
		description = "You are already authenticated!"
		code = http.StatusBadRequest
	}

	if errors.Is(err, handler.ErrNotFound) {
		description = "What are you looking for doesn't exist."
		code = http.StatusNotFound
	}

	if errors.Is(err, handler.ErrShouldReauth) {
		description = "Reauth required!"
		code = http.StatusUnauthorized
	}

	if errors.Is(err, store.ErrPostNotFound) {
		description = "That post doesn't exist."
		code = http.StatusNotFound
	}

	ctx.W.WriteHeader(code)

	if ctx.R.Method != http.MethodGet {
		if _, err := ctx.W.Write(nil); err != nil {
			slog.ErrorContext(ctx, err.Error())
		}
		return
	}

	header := strconv.FormatInt(int64(code), 10) + " " + http.StatusText(code)

	page := ui.ErrorPage(header, description)

	if rerr := page.Render(ctx.W); rerr != nil {
		slog.Error("unexpected error", slog.Any("rendering_error", rerr), slog.Any("handler_error", err))
	}
}
