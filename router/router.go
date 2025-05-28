package router

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/samber/slog-chi"
	"yapp/handler"
	"yapp/storage"
)

func New(s *storage.Storage, l *slog.Logger) *chi.Mux {
	r := chi.NewRouter()

	mountLogger(r, l)
	mount(r, s)

	return r
}

func mount(r chi.Router, s *storage.Storage) {
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.StripSlashes)
	r.Use(middleware.CleanPath)
	r.Use(middleware.Compress(5, "text/javascript", "text/css"))

	wrap := handler.MakeWrapper(s)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/postlist", http.StatusMovedPermanently)
	})

	r.Get("/post/{uuid}", wrap(handler.ViewPost))

	r.Get("/makepost", wrap(handler.ViewMakePost))
	r.Get("/postlist", wrap(handler.ViewPostList))

	r.Post("/post", wrap(handler.PostPost))

	workDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	filesDir := filepath.Join(workDir, "public")
	fileServer, err := handler.FileServer(filesDir)
	if err != nil {
		panic(err)
	}

	r.Get("/public/*", wrap(fileServer))
}

func mountLogger(r chi.Router, l *slog.Logger) {
	slogchiConfig := slogchi.Config{
		DefaultLevel:     slog.LevelDebug,
		ClientErrorLevel: slog.LevelWarn,
		ServerErrorLevel: slog.LevelError,

		WithRequestID: true,
	}
	r.Use(slogchi.NewWithConfig(l, slogchiConfig))
}
