package handler

import (
	"errors"
	"net/http"
)

var ErrNotFound = errors.New("not found")

type CustomMux struct {
	wrapping           *http.ServeMux
	currentMiddlewares []Middleware
	ctx                *Context
}

func NewCustomMux(ctx *Context) *CustomMux {
	return &CustomMux{
		ctx:                ctx,
		wrapping:           http.NewServeMux(),
		currentMiddlewares: make([]Middleware, 0),
	}
}

// Handle registers handlerFunc that handles routes matching the pattern.
// Only registered middlewares before this call will be applied.
func (m *CustomMux) Handle(pattern string, handlerFunc CustomHandlerFunc) {
	applied := UseMiddleware(m.ctx, handlerFunc, m.currentMiddlewares...)
	httpHandlerFunc := func(w http.ResponseWriter, r *http.Request) {
		ctx := m.ctx.Populate(w, r)
		err := applied(ctx)
		if err != nil {
			DefaultErrorHandler(ctx, err)
		}
	}

	m.wrapping.HandleFunc(pattern, httpHandlerFunc)
}

// Use applies middlewares to handlers registered after this call, handlers registered before will not be affected.
func (m *CustomMux) Use(middlewares ...Middleware) {
	m.currentMiddlewares = append(m.currentMiddlewares, middlewares...)
}

// Mount mounts a standard http.handler into the mux, while the handler can not use handler.Context, the middlewares will still be processed.
func (m *CustomMux) Mount(pattern string, handler http.Handler) {
	customHandler := func(ctx *Context) error {
		handler.ServeHTTP(ctx.W, ctx.R)

		return nil
	}
	m.Handle(pattern, customHandler)
}

// Group makes a new sub-mux which groupFunc takes, then mounts it into the mux.
// Registered middlewares before this call will be also registered into the sub-mux.
func (m *CustomMux) Group(pattern string, groupFunc func(*CustomMux)) {
	inner := NewCustomMux(m.ctx)
	inner.Use(m.currentMiddlewares...)
	groupFunc(inner)
	m.wrapping.Handle(pattern, inner)
}

func (m *CustomMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.wrapping.ServeHTTP(w, r)
}
