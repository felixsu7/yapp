package router

import "github.com/go-chi/chi/v5"

func New() chi.Router {
	r := chi.NewRouter()

	registerMiddlewares(r)
	registerRoutes(r)

	return r
}
