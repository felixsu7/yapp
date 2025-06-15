package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"yapp/store"
)

// Middleware is a function that takes a CustomHandlerFunc and returns a new CustomHandlerFunc with added/modified functionality.
type Middleware func(CustomHandlerFunc) CustomHandlerFunc

// UseMiddleware chains middlewares which process the request before passing it to the original handler.
// The first passed middleware will process the request first, not the last one.
func UseMiddleware(ctx *Context, original CustomHandlerFunc, middlewares ...Middleware) CustomHandlerFunc {
	cloned := slices.Clone(middlewares)
	slices.Reverse(cloned) // If not reversed, the first passed middleware would be the last to process the request.

	handlerFunc := original

	for _, wrap := range cloned {
		handlerFunc = wrap(handlerFunc)
	}

	return handlerFunc
}

func Logger(next CustomHandlerFunc) CustomHandlerFunc {
	return func(ctx *Context) error {
		before := time.Now()
		var reqHeaders strings.Builder
		for name, headers := range ctx.R.Header {
			reqHeaders.WriteString(fmt.Sprintf("[%s: %s] ", name, strings.Join(headers, ", ")))
		}

		slog.DebugContext(ctx, "REQUEST", "requestID", ctx.RequestID, "method", ctx.R.Method, "uri", ctx.R.RequestURI, "client_addr", ctx.R.RemoteAddr, "request_headers", strings.TrimSpace(reqHeaders.String()))

		lw := &logWriter{ //nolint:varnamelen
			ResponseWriter: ctx.W,
			code:           http.StatusOK,
			header:         ctx.W.Header(),
		}
		newCtx := ctx.Populate(lw, ctx.R)

		err := next(newCtx)

		var resHeaders strings.Builder
		for name, headers := range lw.header {
			resHeaders.WriteString(fmt.Sprintf("[%s: %q] ", name, strings.Join(headers, ", ")))
		}

		errString := "<no error>"
		if err != nil {
			errString = err.Error()
		}

		slog.DebugContext(ctx, "RESPONSE", "requestID", ctx.RequestID, "status", strconv.FormatInt(int64(lw.code), 10)+" "+http.StatusText(lw.code), "response_headers", strings.TrimSpace(resHeaders.String()), "elapsed", time.Since(before).String(), "err", errString)

		if err != nil {
			return err
		}

		return nil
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

func SessionLoader(next CustomHandlerFunc) CustomHandlerFunc {
	return func(ctx *Context) error {
		_, err := ctx.LoadSession()
		if err != nil && !errors.Is(err, ErrNotLoggedIn) {
			if errors.Is(err, ErrShouldReauth) {
				ctx.DeleteCookie(SessionTokenCookie)
			}

			return err
		}

		return next(ctx)
	}
}

func SessionExpirer(next CustomHandlerFunc) CustomHandlerFunc {
	return func(ctx *Context) error {
		session := ctx.Session()

		if session != nil && session.ExpiresAt.Before(time.Now()) {
			if err := ctx.Store.RevokeSession(ctx, session); err != nil {
				return err
			}

			return store.ErrSessionExpired
		}

		return next(ctx)
	}
}
