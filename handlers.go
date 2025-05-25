package main

import (
	"errors"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
	"socmedclone/components"
)

func viewHandler(w http.ResponseWriter, r *http.Request) {
	title := chi.URLParam(r, "title")
	p := NewPage(title)

	if err := p.Load(); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			c := components.View(p.Title, "", false)
			if err := c.Render(r.Context(), w); err != nil {
				internalServerError(w, err)
			}

			return
		}

		internalServerError(w, err)

		return
	}

	c := components.View(p.Title, string(linkify(p.Body)), true)
	if err := c.Render(r.Context(), w); err != nil {
		internalServerError(w, err)
	}
}

func editHandler(w http.ResponseWriter, r *http.Request) {
	title := chi.URLParam(r, "title")
	p := NewPage(title)

	if err := p.Load(); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			internalServerError(w, err)

			return
		}
	}

	c := components.Edit(p.Title, string(p.Body))

	if err := c.Render(r.Context(), w); err != nil {
		internalServerError(w, err)
	}
}

func listHandler(w http.ResponseWriter, r *http.Request) {
	files, err := filepath.Glob("./data/*.txt")
	if err != nil {
		internalServerError(w, err)

		return
	}

	for i, name := range files {
		suffixTrimmed := strings.TrimSuffix(name, ".txt")
		files[i] = strings.TrimPrefix(suffixTrimmed, "data/")
	}

	c := components.List(files)
	if err := c.Render(r.Context(), w); err != nil {
		internalServerError(w, err)
	}
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	title := chi.URLParam(r, "title")
	body := r.FormValue("body")

	p := Page{Title: title, Body: []byte(body)}
	if err := p.Save(); err != nil {
		internalServerError(w, err)

		return
	}

	http.Redirect(w, r, "/view/"+p.Title, http.StatusFound)
}
