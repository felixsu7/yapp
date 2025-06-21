// Package routes provides the routes for the application, as well as a single New function returning a custom router with all of routes and middlewares registered.
package handler

import (
	"net/http"

	"yapp"
	"yapp/handler/ui"
	"yapp/service"
)

type Handlable interface {
	Handle(string, http.Handler)
}

func Install(r Handlable, services *service.Services) {
	currentMiddlewares := make([]Middleware, 0)

	use := func(middlewares ...Middleware) {
		currentMiddlewares = append(currentMiddlewares, middlewares...)
	}
	install := func(pattern string, handler http.HandlerFunc) {
		applied := UseMiddleware(handler, currentMiddlewares...)
		r.Handle(pattern, applied)
	}

	get := func(pattern string, handler func(*service.Services) http.HandlerFunc) {
		install("GET "+pattern, handler(services))
	}
	post := func(pattern string, handler func(*service.Services) http.HandlerFunc) {
		install("POST "+pattern, handler(services))
	}

	use(Logger)

	// Catch-all 404 handler
	install("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			w.WriteHeader(http.StatusNotFound)
			ui.SafeRender(w, ui.ErrorPage(ui.ErrorProps{
				Subtitle: "What are you looking for doesn't exist.",
				Code:     http.StatusNotFound,
			}))
			return
		}
	})

	install("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, yapp.RouteIndex, http.StatusMovedPermanently)
	})

	install(yapp.RouteOldFavicon, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, yapp.RouteNewFavicon, http.StatusMovedPermanently)
	})

	publicFS := yapp.PublicFiles()

	install(yapp.RoutePublicDir, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=604800, immutable")
		http.ServeFileFS(w, r, publicFS, r.URL.Path)
	})

	// r.Use(SessionLoader, SessionExpirer)

	get(yapp.RouteHome, HomePage)
	get(yapp.RouteRegister, RegisterPage)
	get(yapp.RouteLogin, LoginPage)

	post(yapp.RouteRegister, RegisterSubmit)
	post(yapp.RouteLogin, LoginSubmit)
	post(yapp.RouteLogout, Logout)

	get(yapp.RouteViewPost, ViewPost)
	get(yapp.RoutePostList, ViewPostList)
	get(yapp.RoutePostList+"/{index}", ViewPostList)

	get(yapp.RouteNewPost, ViewNewPost)
	post(yapp.RoutePost, PostPost)
}
