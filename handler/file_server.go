package handler

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"yapp"
	"yapp/storage"
)

// Note that once a file is cached in memory, updating the file
// in the filesystem does not update the cache.
func FileServer(name string) (CustomHandlerFunc, error) {
	cache := make(map[string]struct {
		body    []byte
		modtime time.Time
	})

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

			stat, err := f.Stat()
			if err != nil {
				return err
			}

			cache[name] = struct {
				body    []byte
				modtime time.Time
			}{
				body:    body,
				modtime: stat.ModTime(),
			}
		}

		f := cache[name]
		rs := bytes.NewReader(f.body)

		http.ServeContent(w, r, name, f.modtime, rs)

		return nil
	}, nil
}
