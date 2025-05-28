package handler

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"yapp"
	"yapp/storage"
)

func FileServer(name string) (CustomHandlerFunc, error) {
	cache := make(map[string][]byte)

	// Memory leak.
	root, err := os.OpenRoot(name)
	if err != nil {
		return nil, err
	}

	return func(w http.ResponseWriter, r *http.Request, s *storage.Storage) error {
		name := filepath.Base(r.URL.Path)
		if _, exists := cache[name]; !exists {
			f, err := root.Open(name)
			defer func() {
				if err := f.Close(); err != nil {
					panic(err)
				}
			}()

			if err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					return yapp.NewError("file not found", http.StatusNotFound)
				}

				return err
			}

			body, err := io.ReadAll(f)
			if err != nil {
				return err
			}

			cache[name] = body
		}

		f := cache[name]

		mime := "text/plain"
		switch filepath.Ext(name) {
		case ".js":
			mime = "text/javascript"
		case ".css":
			mime = "text/css"
		case ".ico":
			mime = "image/vnd.microsoft.icon"
		case ".jpeg":
			mime = "image/jpeg"
		case ".jpg":
			mime = "image/jpeg"
		case ".png":
			mime = "image/png"
		case ".svg":
			mime = "image/svg+xml"
		case ".webp":
			mime = "image/webp"
		}

		w.Header().Set("Content-Type", mime)
		w.WriteHeader(http.StatusFound)

		// TODO Caching headers and cache compressed files, not using the Compress middleware.

		_, err := w.Write(f)
		if err != nil {
			return err
		}

		return nil
	}, nil
}
