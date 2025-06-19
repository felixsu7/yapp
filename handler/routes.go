// Package routes provides the routes for the application, as well as a single New function returning a custom router with all of routes and middlewares registered.
package handler

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"yapp"
	"yapp/handler/ui"
	"yapp/service"
)

type Handlable interface {
	Handle(string, http.Handler)
}

// Middleware is a function that takes a CustomHandlerFunc and returns a new CustomHandlerFunc with added/modified functionality.
type Middleware func(http.HandlerFunc) http.HandlerFunc

// UseMiddleware chains middlewares which process the request before passing it to the original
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
		http.Redirect(w, r, yapp.RouteIndex, http.StatusMovedPermanently)
	})

	install(yapp.RouteOldFavicon, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, yapp.RouteNewFavicon, http.StatusMovedPermanently)
	})

	publicFS := yapp.PublicFiles()

	install(yapp.RoutePublicDir, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=604800, immutable")
		http.ServeFileFS(w, r, publicFS, r.URL.Path)
	})

	// r.Use(SessionLoader, SessionExpirer)

	get(yapp.RouteHome, HomePage)
	get(yapp.RouteRegister, RegisterPage)
	get(yapp.RouteLogin, LoginPage)

	post(yapp.RouteRegister, RegisterSubmit)
	post(yapp.RouteLogin, LoginSubmit)
	post(yapp.RouteLogout, Logout)

	get(yapp.RouteViewPost, ViewPost)
	get(yapp.RoutePostList, ViewPostList)
	get(yapp.RoutePostList+"/{index}", ViewPostList)

	get(yapp.RouteNewPost, ViewNewPost)
	post(yapp.RoutePost, PostPost)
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
