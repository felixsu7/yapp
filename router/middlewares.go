package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func registerMiddlewares(r chi.Router) {
	r.Use(middleware.Logger)
}
