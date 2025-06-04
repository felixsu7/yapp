package router

import (
	"net/http"
	"os"
	"path/filepath"

	"yapp/handler"
	"yapp/handler/routes"
	"yapp/middleware"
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

	handle("GET /home", routes.HomePage)

	workDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	filesDir := filepath.Join(workDir, "public")
	fileServer, err := routes.FileServer(filesDir)
	if err != nil {
		panic(err)
	}
	handle("GET /public/", fileServer)

	handle("GET /register", routes.RegisterPage)
	handle("GET /login", routes.LoginPage)

	handle("POST /register", routes.RegisterSubmit)
	handle("POST /login", routes.LoginSubmit)
	handle("POST /logout", routes.Logout)

	handle("GET /post/{uuid}", routes.ViewPost)
	handle("GET /makepost", routes.ViewMakePost)
	handle("GET /postlist", routes.ViewPostList)
	handle("POST /post", routes.PostPost)

	handler := middleware.Chain(mainMux)

	return handler
}
