package router

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httplog/v2"
	"yapp/database"
	"yapp/handler"
)

func MakeHandlerWrapper(db *database.Database) func(handler.CustomHandlerFunc) http.HandlerFunc {
	return func(hf handler.CustomHandlerFunc) http.HandlerFunc {
		ch := handler.CustomHandler{
			Fn: hf,
			Db: db,
		}

		return ch.ServeHTTP
	}
}

func mount(r chi.Router, db *database.Database) {
	wrap := MakeHandlerWrapper(db)

	logger := httplog.NewLogger("yapp", httplog.Options{
		// JSON:             true,
		LogLevel:         slog.LevelDebug,
		Concise:          true,
		RequestHeaders:   true,
		MessageFieldName: "message",
		// TimeFieldFormat: time.RFC850,
		QuietDownRoutes: []string{
			"/",
			"/ping",
		},
		QuietDownPeriod: 10 * time.Second,
		// SourceFieldName: "source",
	})
	r.Use(httplog.RequestLogger(logger))

	r.Use(middleware.Recoverer)
	r.Use(middleware.StripSlashes)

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

func New(db *database.Database) *chi.Mux {
	r := chi.NewRouter()

	mount(r, db)

	return r
}
