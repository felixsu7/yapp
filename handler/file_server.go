package handler

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
)

// Note that once a file is cached in memory, updating the file
// in the filesystem does not update the cache.
func FileServer(dir string) (CustomHandlerFunc, error) {
	// Memory leak.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}

	return func(ctx *Context) error {
		filename := filepath.Base(ctx.R.URL.Path)
		f, err := root.Open(filename)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return NewError("file not found", http.StatusNotFound)
			}

			return err
		}
		defer func() {
			if err := f.Close(); err != nil {
				panic(err)
			}
		}()

		content, err := io.ReadAll(f)
		if err != nil {
			return err
		}

		stat, err := f.Stat()
		if err != nil {
			return err
		}

		rs := bytes.NewReader(content)

		http.ServeContent(ctx.W, ctx.R, filename, stat.ModTime(), rs)

		return nil
	}, nil
}
