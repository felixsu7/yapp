package handler

import (
	"maragu.dev/gomponents"
)

type CustomHandlerFunc func(*Context) error

// CustomHandler is a custom http.Handler designed to take in handler.Context, which contains more essential structs aside from http.ResponseWriter and http.Request; as well as being able to return an error, which can be handled on top level.
// type CustomHandler struct {
// 	Fn  CustomHandlerFunc
// 	Ctx *Context
// }
//
// func (h CustomHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
// 	ctx := h.Ctx.Populate(w, r)
// 	err := h.Fn(ctx)
// 	if err != nil {
// 		DefaultErrorHandler(ctx, err)
// 	}
// }

func StaticPage(page gomponents.Node) CustomHandlerFunc {
	return func(ctx *Context) error {
		return page.Render(ctx.W)
	}
}
