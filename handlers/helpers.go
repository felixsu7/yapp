package handlers

import (
	"log/slog"
	"net/http"

	"yapp/components"

	"maragu.dev/gomponents"
)

func internalServerError(w http.ResponseWriter, err error) {
	slog.Error("", slog.Any("error", err))
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

func fullPageRender(w http.ResponseWriter, _ *http.Request, n gomponents.Node) {
	wrapped := components.FullPageWrapper(n)
	if err := wrapped.Render(w); err != nil {
		internalServerError(w, err)
	}
}
