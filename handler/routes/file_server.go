package routes

import (
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"yapp/handler"
)

var ErrFileNotFound = errors.New("file not found")

func FileServer(dir string) (handler.CustomHandlerFunc, error) {
	// Memory leak.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}

	return func(ctx *handler.Context) error {
		assetName := filepath.Base(ctx.R.URL.Path)
		asset, err := root.Open(assetName)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return ErrFileNotFound
			}

			return err
		}

		defer func() {
			if err := asset.Close(); err != nil {
				slog.ErrorContext(ctx, err.Error())
			}
		}()

		stat, err := asset.Stat()
		if err != nil {
			return err
		}

		http.ServeContent(ctx.W, ctx.R, assetName, stat.ModTime(), asset)

		return nil
	}, nil
}
