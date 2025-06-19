// Package routes provides the routes for the application, as well as a single New function returning a custom router with all of routes and middlewares registered.
package routes

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"yapp"
	"yapp/handler"
	"yapp/handler/ui"
	"yapp/service"
)

type Handlable interface {
	Handle(string, http.Handler)
}

// Middleware is a function that takes a CustomHandlerFunc and returns a new CustomHandlerFunc with added/modified functionality.
type Middleware func(http.HandlerFunc) http.HandlerFunc

// UseMiddleware chains middlewares which process the request before passing it to the original handler.
// The first passed middleware will process the request first, not the last one.
func UseMiddleware(original http.HandlerFunc, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		original = middlewares[i](original)
	}

	return original
}

func Install(r Handlable, services *service.Services) {
	currentMiddlewares := make([]Middleware, 0)
	use := func(middlewares ...Middleware) {
		currentMiddlewares = append(currentMiddlewares, middlewares...)
	}
	install := func(pattern string, handler http.HandlerFunc) {
		applied := UseMiddleware(handler, currentMiddlewares...)
		r.Handle(pattern, applied)
	}
	get := func(pattern string, handler func(*service.Services) http.HandlerFunc) {
		install("GET "+pattern, handler(services))
	}
	post := func(pattern string, handler func(*service.Services) http.HandlerFunc) {
		install("POST "+pattern, handler(services))
	}

	use(Logger)

	// Catch-all 404 handler
	install("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			w.WriteHeader(http.StatusNotFound)
			SafeRender(w, ui.ErrorPage(ui.ErrorProps{
				Title:    "404 Not Found",
				Subtitle: "What are you looking for doesn't exist.",
				Code:     http.StatusNotFound,
			}))
			return
		}
	})

	install("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, handler.RouteIndex, http.StatusMovedPermanently)
	})

	install(handler.RouteOldFavicon, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, handler.RouteNewFavicon, http.StatusMovedPermanently)
	})

	publicFS := yapp.PublicFiles()

	install(handler.RoutePublicDir, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=604800, immutable")
		http.ServeFileFS(w, r, publicFS, r.URL.Path)
	})

	// r.Use(handler.SessionLoader, handler.SessionExpirer)

	get(handler.RouteHome, HomePage)
	get(handler.RouteRegister, RegisterPage)
	get(handler.RouteLogin, LoginPage)

	post(handler.RouteRegister, RegisterSubmit)
	post(handler.RouteLogin, LoginSubmit)
	post(handler.RouteLogout, Logout)

	get(handler.RouteViewPost, ViewPost)
	get(handler.RoutePostList, ViewPostList)
	get(handler.RoutePostList+"/{index}", ViewPostList)

	get(handler.RouteNewPost, ViewNewPost)
	post(handler.RoutePost, PostPost)
}

func Logger(next http.HandlerFunc) http.HandlerFunc {
	reqIDCounter := atomic.Uint64{}
	return func(w http.ResponseWriter, r *http.Request) {
		before := time.Now()
		var reqHeaders strings.Builder
		for name, headers := range r.Header {
			reqHeaders.WriteString(fmt.Sprintf("[%s: %s] ", name, strings.Join(headers, ", ")))
		}

		reqID := reqIDCounter.Add(1)

		slog.Debug("REQUEST", "requestID", reqID, "method", r.Method, "uri", r.RequestURI, "client_addr", r.RemoteAddr, "request_headers", strings.TrimSpace(reqHeaders.String()))

		lw := &logWriter{ //nolint:varnamelen
			ResponseWriter: w,
			code:           http.StatusOK,
			header:         w.Header(),
			body:           make([]byte, 0),
		}

		next(lw, r)

		var resHeaders strings.Builder
		for name, headers := range lw.header {
			resHeaders.WriteString(fmt.Sprintf("[%s: %q] ", name, strings.Join(headers, ", ")))
		}

		slog.Debug("RESPONSE", "requestID", reqID, "status", strconv.FormatInt(int64(lw.code), 10)+" "+http.StatusText(lw.code), "response_headers", strings.TrimSpace(resHeaders.String()), "elapsed", time.Since(before).String())
	}
}

type logWriter struct {
	http.ResponseWriter
	code   int
	header http.Header
	body   []byte
}

func (lw *logWriter) Write(body []byte) (int, error) {
	lw.body = append(lw.body, body...)

	return lw.ResponseWriter.Write(body)
}

func (lw *logWriter) Header() http.Header {
	return lw.header
}

func (lw *logWriter) WriteHeader(code int) {
	lw.code = code
	lw.ResponseWriter.WriteHeader(code)
}

// Unwrap supports http.ResponseController.
func (lw *logWriter) Unwrap() http.ResponseWriter { return lw.ResponseWriter }

//
// func errorHandler(ctx *handler.Context, err error) {
// 	description := fmt.Sprintf("unexpected error: %s", err.Error())
// 	code := http.StatusInternalServerError
//
// 	if errors.Is(err, handler.ErrSessionNotLoaded) || errors.Is(err, handler.ErrNotLoggedIn) {
// 		description = "This action requires logging in."
// 		code = http.StatusUnauthorized
// 	}
//
// 	if errors.Is(err, ErrMalformedPageIndex) || errors.Is(err, store.ErrMalformedPostID) {
// 		description = "Malformed input(s), this could be a bug!"
// 		code = http.StatusBadRequest
// 	}
//
// 	if errors.Is(err, ErrAlreadyLoggedIn) {
// 		description = "You are already authenticated!"
// 		code = http.StatusBadRequest
// 	}
//
// 	if errors.Is(err, handler.ErrNotFound) {
// 		description = "What are you looking for doesn't exist."
// 		code = http.StatusNotFound
// 	}
//
// 	if errors.Is(err, handler.ErrShouldReauth) {
// 		description = "Reauth required!"
// 		code = http.StatusUnauthorized
// 	}
//
// 	if errors.Is(err, store.EpostNotFound) {
// 		description = "That post doesn't exist."
// 		code = http.StatusNotFound
// 	}
//
// 	ctx.W.WriteHeader(code)
//
// 	header := strconv.FormatInt(int64(code), 10) + " " + http.StatusText(code)
//
// 	page := ui.ErrorPage(header, description)
//
// 	if rerr := page.Render(ctx.W); rerr != nil {
// 		slog.Error("unexpected error", slog.Any("rendering_error", rerr), slog.Any("handler_error", err))
// 	}
// }
