package router

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/samber/slog-chi"
	"yapp/handler"
	"yapp/storage"
)

func MakeHandlerWrapper(s *storage.Storage) func(handler.CustomHandlerFunc) http.HandlerFunc {
	return func(hf handler.CustomHandlerFunc) http.HandlerFunc {
		ch := handler.CustomHandler{
			Fn: hf,
			S:  s,
		}

		return ch.ServeHTTP
	}
}

func mount(r chi.Router, s *storage.Storage) {
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.StripSlashes)
	r.Use(middleware.CleanPath)

	wrap := MakeHandlerWrapper(s)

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

	filesDir := http.Dir(filepath.Join(workDir, "public"))
	fileServer(r, "/public", filesDir)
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

// fileServer conveniently sets up a http.fileServer handler to serve
// static files from a http.FileSystem.
func fileServer(r chi.Router, path string, root http.FileSystem) {
	if strings.ContainsAny(path, "{}*") {
		panic("FileServer does not permit any URL parameters.")
	}

	if path != "/" && path[len(path)-1] != '/' {
		r.Get(path, http.RedirectHandler(path+"/", http.StatusMovedPermanently).ServeHTTP)
		path += "/"
	}

	path += "*"

	r.Get(path, func(w http.ResponseWriter, r *http.Request) {
		rctx := chi.RouteContext(r.Context())
		pathPrefix := strings.TrimSuffix(rctx.RoutePattern(), "/*")
		fs := http.StripPrefix(pathPrefix, http.FileServer(root))
		fs.ServeHTTP(w, r)
	})
}

func New(s *storage.Storage, l *slog.Logger) *chi.Mux {
	r := chi.NewRouter()

	mountLogger(r, l)
	mount(r, s)

	return r
}
