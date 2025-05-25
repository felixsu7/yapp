package main

import (
	"bytes"
	"errors"
	"html/template"
	"io/fs"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	templates = template.Must(template.ParseGlob("./templates/*.html"))
	validPath = regexp.MustCompile("^/(edit|save|view|list)/([a-zA-Z0-9 ]+)$")
)

func viewHandler(w http.ResponseWriter, r *http.Request, title string) error {
	p := NewPage(title)

	if err := p.Load(); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return renderTemplate(w, "pagenotexist", &p)
		}

		return err
	}

	buf := bytes.Buffer{}
	// We need to transform the contents before sending it.
	// Though this is a lazy hack.
	if err := templates.ExecuteTemplate(&buf, "view.html", p); err != nil {
		return err
	}
	_, err := w.Write(linkify(buf.Bytes()))

	return err
}

func editHandler(w http.ResponseWriter, r *http.Request, title string) error {
	p := NewPage(title)

	if err := p.Load(); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}

	return renderTemplate(w, "edit", &p)
}

func saveHandler(w http.ResponseWriter, r *http.Request, title string) error {
	body := r.FormValue("body")

	p := Page{Title: title, Body: []byte(body)}
	if err := p.Save(); err != nil {
		return err
	}

	http.Redirect(w, r, "/view/"+p.Title, http.StatusFound)

	return nil
}

func listHandler(w http.ResponseWriter, r *http.Request) {
	files, err := filepath.Glob("./pages/*.txt")
	if err != nil {
		internalServerError(w, err)

		return
	}

	for i, name := range files {
		suffixTrimmed := strings.TrimSuffix(name, ".txt")
		files[i] = strings.TrimPrefix(suffixTrimmed, "pages/")
	}

	if err := templates.ExecuteTemplate(w, "list.html", files); err != nil {
		internalServerError(w, err)
	}
}

func makeHandler(fn func(http.ResponseWriter, *http.Request, string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m := validPath.FindStringSubmatch(r.URL.Path)
		if m == nil {
			http.NotFound(w, r)

			return
		}

		if err := fn(w, r, m[2]); err != nil {
			internalServerError(w, err)
		}
	}
}
