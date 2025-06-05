package handler

import (
	"net/http"
)

type CustomMux struct {
	wrapping *http.ServeMux
	handler  CustomHandlerFunc
	ctx      *Context
}

func NewCustomMux(ctx *Context) *CustomMux {
	mux := http.NewServeMux()

	return &CustomMux{
		wrapping: mux,
		handler: func(ctx *Context) error {
			mux.ServeHTTP(ctx.W, ctx.R)

			return nil
		},
		ctx: ctx,
	}
}

func (m *CustomMux) Handle(pattern string, handlerFunc CustomHandlerFunc) {
	httpHandlerFunc := func(w http.ResponseWriter, r *http.Request) {
		ctx := m.ctx.Populate(w, r)
		err := handlerFunc(ctx)
		if err != nil {
			DefaultErrorHandler(ctx, err)
		}
	}

	m.wrapping.HandleFunc(pattern, httpHandlerFunc)
}

// Use applies middlewares to the mux, middlewares will affect all handlers including ones registered before; consider CustomMux.Group() if specific middlewares only on certain routes is desired.
func (m *CustomMux) Use(middlewares ...Middleware) {
	m.handler = UseMiddleware(m.ctx, m.handler, middlewares...)
}

func (m *CustomMux) Mount(pattern string, handler http.Handler) {
	m.wrapping.Handle(pattern, handler)
}

// Group makes a new sub-mux which groupFunc takes, then mounts it into the mux.
func (m *CustomMux) Group(pattern string, groupFunc func(*CustomMux)) {
	inner := NewCustomMux(m.ctx)
	groupFunc(inner)
	m.Mount(pattern, inner)
}

func (m *CustomMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := m.ctx.Populate(w, r)
	err := m.handler(ctx)
	// This error either comes from the middlewares (somehow) or the wrapped http.ServeMux.
	// Errors from actual handlers will be handled in a closure on CustomMux.Handle.
	if err != nil {
		DefaultErrorHandler(ctx, err)
	}
}
