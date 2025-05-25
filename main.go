package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/view/index", http.StatusMovedPermanently)
	})

	r.Get("/view/{title}", viewHandler)
	r.Get("/edit/{title}", editHandler)
	r.Get("/list", listHandler)

	r.Post("/save/{title}", saveHandler)

	http.ListenAndServe(":8080", r)
}
