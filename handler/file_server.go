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
		assetName := filepath.Base(ctx.R.URL.Path)
		asset, err := root.Open(assetName)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return NewError("file not found", http.StatusNotFound)
			}

			return err
		}
		defer func() {
			if err := asset.Close(); err != nil {
				panic(err)
			}
		}()

		data, err := io.ReadAll(asset)
		if err != nil {
			return err
		}

		stat, err := asset.Stat()
		if err != nil {
			return err
		}

		rs := bytes.NewReader(data)

		http.ServeContent(ctx.W, ctx.R, assetName, stat.ModTime(), rs)

		return nil
	}, nil
}
