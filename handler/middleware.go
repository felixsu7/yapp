package handler

import (
	"errors"
	"fmt"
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

func Logger(next CustomHandlerFunc) CustomHandlerFunc {
	return func(ctx *Context) error {
		var sb strings.Builder
		sb.WriteString(" - ")
		for name, headers := range ctx.R.Header {
			sb.WriteString(fmt.Sprintf("[%s: %q] ", name, strings.Join(headers, ", ")))
		}

		msg := fmt.Sprintf("%s %s from %s%s", ctx.R.Method, ctx.R.RequestURI, ctx.R.RemoteAddr, sb.String())
		ctx.Log.DebugContext(ctx, msg)

		return next(ctx)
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
