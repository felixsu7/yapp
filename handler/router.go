// Package handler provides a custom router that uses custom handlers type, as well as Context which is associcated with the current session and request.
package handler

import (
	"errors"
	"log/slog"
	"net/http"
)

var ErrNotFound = errors.New("not found")

type CustomHandlerFunc func(*Context) error

type CustomRouter struct {
	wrapping           *http.ServeMux
	currentMiddlewares []Middleware
	ctx                *Context
	errorHandler       func(*Context, error)
}

func NewCustomRouter(ctx *Context) *CustomRouter {
	return &CustomRouter{
		ctx:                ctx,
		wrapping:           http.NewServeMux(),
		currentMiddlewares: make([]Middleware, 0),
		errorHandler: func(ctx *Context, err error) {
			http.Error(ctx.W, err.Error(), http.StatusInternalServerError)
			slog.Error(err.Error())
		},
	}
}

// Handle registers handlerFunc that handles routes matching the pattern.
// Only registered middlewares before this call will be applied.
func (cr *CustomRouter) Handle(pattern string, handlerFunc CustomHandlerFunc) {
	applied := UseMiddleware(cr.ctx, handlerFunc, cr.currentMiddlewares...)
	httpHandlerFunc := func(w http.ResponseWriter, r *http.Request) {
		ctx := cr.ctx.Populate(w, r)
		err := applied(ctx)
		if err != nil {
			cr.errorHandler(ctx, err)
		}
	}

	cr.wrapping.HandleFunc(pattern, httpHandlerFunc)
}

func (cr *CustomRouter) Get(pattern string, handlerFunc CustomHandlerFunc) {
	cr.Handle("GET "+pattern, handlerFunc)
}

func (cr *CustomRouter) Post(pattern string, handlerFunc CustomHandlerFunc) {
	cr.Handle("POST "+pattern, handlerFunc)
}

// Use applies middlewares to handlers registered after this call, handlers registered before will not be affected.
func (r *CustomRouter) Use(middlewares ...Middleware) {
	r.currentMiddlewares = append(r.currentMiddlewares, middlewares...)
}

// Mount mounts a standard http.handler into the router, while the handler can not use handler.Context, the middlewares will still be processed.
// func (r *CustomRouter) Mount(pattern string, handler http.Handler) {
// 	customHandler := func(ctx *Context) error {
// 		handler.ServeHTTP(ctx.W, ctx.R)
//
// 		return nil
// 	}
// 	r.Handle(pattern, customHandler)
// }

// Group makes a new subrouter which groupFunc takes, then mounts it into the router.
// Registered middlewares before this call will be also registered into the subrouter.
// func (r *CustomRouter) Group(pattern string, groupFunc func(*CustomRouter)) {
// 	inner := NewCustomRouter(r.ctx)
// 	inner.Use(r.currentMiddlewares...)
// 	groupFunc(inner)
// 	r.wrapping.Handle(pattern, inner)
// }

func (r *CustomRouter) UseErrorHandler(handler func(*Context, error)) {
	r.errorHandler = handler
}

func (cr *CustomRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	cr.wrapping.ServeHTTP(w, r)
}
