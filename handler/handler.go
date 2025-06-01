package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"maragu.dev/gomponents"
)

type CustomHandlerFunc func(*Context) error

type HandlerWrapperFunc func(CustomHandlerFunc) http.HandlerFunc

type CustomHandler struct {
	Fn  CustomHandlerFunc
	Ctx *Context
}

func (h CustomHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := h.Ctx.Populate(w, r)
	err := h.Fn(ctx)
	if err != nil {
		var appErr Error

		var asserted Error
		ok := errors.As(err, &asserted)

		if ok {
			appErr = asserted
		} else {
			slog.ErrorContext(r.Context(), err.Error())
		}

		appErr.ServeHTTP(w, r)
	}
}

func StaticPage(page gomponents.Node) CustomHandlerFunc {
	return func(ctx *Context) error {
		return page.Render(ctx.W)
	}
}
