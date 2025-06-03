package router

import (
	"net/http"
	"os"
	"path/filepath"

	"yapp/component"
	"yapp/handler"
)

func New(ctx *handler.Context) http.Handler {
	mainMux := http.NewServeMux()

	handle := func(pattern string, hf handler.CustomHandlerFunc) {
		wrapped := handler.CustomHandler{
			Fn:  hf,
			Ctx: ctx,
		}

		mainMux.Handle(pattern, wrapped)
	}

	mainMux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/home", http.StatusMovedPermanently)
	})

	handle("GET /home", handler.HomePage)

	workDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	filesDir := filepath.Join(workDir, "public")
	fileServer, err := handler.FileServer(filesDir)
	if err != nil {
		panic(err)
	}
	handle("GET /public/", fileServer)

	handle("GET /register", handler.StaticPage(component.RegisterPage()))
	handle("GET /login", handler.StaticPage(component.LoginPage()))

	handle("POST /register", handler.RegisterSubmit)
	handle("POST /login", handler.LoginSubmit)

	handle("GET /post/{uuid}", handler.ViewPost)
	handle("GET /makepost", handler.ViewMakePost)
	handle("GET /postlist", handler.ViewPostList)
	handle("POST /post", handler.PostPost)

	handler := Chain(mainMux)

	return handler
}

type Middleware func(http.Handler) http.Handler

func Chain(h http.Handler, middlewares ...Middleware) http.Handler {
	for _, m := range middlewares {
		h = m(h)
	}

	return h
}
