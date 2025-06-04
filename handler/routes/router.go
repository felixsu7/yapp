package routes

import (
	"net/http"
	"os"
	"path/filepath"

	"yapp/handler"
)

func NewRouter(ctx *handler.Context) http.Handler {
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

	handle("GET /home", HomePage)

	workDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	filesDir := filepath.Join(workDir, "public")
	fileServer, err := FileServer(filesDir)
	if err != nil {
		panic(err)
	}
	handle("GET /public/", fileServer)

	handle("GET /register", RegisterPage)
	handle("GET /login", LoginPage)

	handle("POST /register", RegisterSubmit)
	handle("POST /login", LoginSubmit)
	handle("POST /logout", Logout)

	handle("GET /post/{uuid}", ViewPost)
	handle("GET /makepost", ViewMakePost)
	handle("GET /postlist", ViewPostList)
	handle("POST /post", PostPost)

	handler := handler.Chain(mainMux)

	return handler
}
