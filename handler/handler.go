package handler

import (
	"net/http"

	"maragu.dev/gomponents"
)

type CustomHandlerFunc func(*Context) error

type CustomHandler struct {
	Fn  CustomHandlerFunc
	Ctx *Context
}

func (h CustomHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := h.Ctx.Populate(w, r)
	err := h.Fn(ctx)
	if err != nil {
		ErrorHandler(ctx, err)
	}
}

func StaticPage(page gomponents.Node) CustomHandlerFunc {
	return func(ctx *Context) error {
		return page.Render(ctx.W)
	}
}
