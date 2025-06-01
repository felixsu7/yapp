package handler

import (
	"log/slog"
	"net/http"

	"yapp/storage"
)

// Context acts as a container of many structs that are used by the handlers.
// Thus cutting down on long function signatures and providing helper methods in a cleaner way.

// If W and R is nil, the context is not in the scope of a request.
// It is not like context.Context though, maybe rename it to avoid confusion?
type Context struct {
	W   http.ResponseWriter
	R   *http.Request
	S   *storage.Storage
	Log *slog.Logger
}

// Returns a new Context holding structs that does not change per request; Use Context.Populate for handlers.
func NewContext(
	s *storage.Storage,
	l *slog.Logger,
) *Context {
	return &Context{
		S:   s,
		Log: l,
	}
}

// Returns a copy of ctx that has been populated with structs only relevant to the current request.
// Handlers does not need to do this as CustomHandler.ServeHTTP already does it.
func (ctx *Context) Populate(w http.ResponseWriter, r *http.Request) *Context {
	return &Context{
		W:   w,
		R:   r,
		S:   ctx.S,
		Log: ctx.Log,
	}
}
