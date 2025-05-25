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
	exists := true

	if err := p.Load(); err != nil {
		exists = false

		if !errors.Is(err, fs.ErrNotExist) {
			internalServerError(w, err)

			return
		}
	}

	c := components.ViewComponent(p.Title, p.Body, exists)
	fullPageRender(w, r, c)
}

func editHandler(w http.ResponseWriter, r *http.Request) {
	title := chi.URLParam(r, "title")
	p := NewPage(title)

	if err := p.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		internalServerError(w, err)

		return
	}

	c := components.EditComponent(p.Title, p.Body)
	fullPageRender(w, r, c)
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

	c := components.ListComponent(files)
	fullPageRender(w, r, c)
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
