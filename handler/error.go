package handler

import (
	"log/slog"
	"net/http"
)

// DefaultErrorHandler is basically a catch-all error handler that can be called with any errors and it will present to the client with the correct message.
// In some cases, it can fix some problems as well.
func DefaultErrorHandler(ctx *Context, err error) {
	http.Error(ctx.W, err.Error(), http.StatusInternalServerError)
	slog.Error(err.Error())
}
