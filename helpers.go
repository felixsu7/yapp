package main

import (
	"log"
	"net/http"

	"maragu.dev/gomponents"
	"socmedclone/components"
)

func internalServerError(w http.ResponseWriter, err error) {
	log.Println(err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

func fullPageRender(w http.ResponseWriter, _ *http.Request, n gomponents.Node) {
	wrapped := components.FullPageWrapper(n)
	if err := wrapped.Render(w); err != nil {
		internalServerError(w, err)
	}
}
