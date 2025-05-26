package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"yapp/handlers"
)

func registerRoutes(r chi.Router) {
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/view/index", http.StatusMovedPermanently)
	})

	r.Get("/view/{title}", handlers.ViewHandler)
	r.Get("/edit/{title}", handlers.EditHandler)
	r.Get("/list", handlers.ListHandler)

	r.Post("/save/{title}", handlers.SaveHandler)

	publicDir := http.FileServer(http.Dir("public"))
	r.Handle("/public/*", http.StripPrefix("/public/", publicDir))
}
