package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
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

func RequestLogger(next CustomHandlerFunc) CustomHandlerFunc {
	return func(ctx *Context) error {
		var sb strings.Builder
		for name, headers := range ctx.R.Header {
			sb.WriteString(fmt.Sprintf("[%s: %q] ", name, strings.Join(headers, ", ")))
		}

		msg := fmt.Sprintf("REQUEST (%s): %s %s from %s %s", ctx.RequestID, ctx.R.Method, ctx.R.RequestURI, ctx.R.RemoteAddr, sb.String())
		slog.DebugContext(ctx, msg)

		return next(ctx)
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

func ResponseLogger(next CustomHandlerFunc) CustomHandlerFunc {
	return func(ctx *Context) error {
		lw := &logWriter{ //nolint:varnamelen
			ResponseWriter: ctx.W,
			code:           http.StatusOK,
			header:         ctx.W.Header(),
		}
		newCtx := ctx.Populate(lw, ctx.R)
		err := next(newCtx)

		var sb strings.Builder
		for name, headers := range lw.header {
			sb.WriteString(fmt.Sprintf("[%s: %q] ", name, strings.Join(headers, ", ")))
		}

		msg := fmt.Sprintf("RESPONSE (%s): %d %s %s", ctx.RequestID, lw.code, http.StatusText(lw.code), sb.String())
		slog.DebugContext(ctx, msg)

		if err != nil {
			return err
		}

		return nil
	}
}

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
