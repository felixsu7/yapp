package handler

import (
	"log/slog"
	"net/http"

	"yapp/handler/ui"
)

func ErrorHandler(w http.ResponseWriter, r *http.Request, props ui.ErrorProps) {
	if props.Code == 0 {
		props.Code = http.StatusInternalServerError
	}
	w.WriteHeader(props.Code)
	ui.SafeRender(w, ui.ErrorPage(props))
}

func InternalServerError(w http.ResponseWriter, r *http.Request, err error) {
	ErrorHandler(w, r, ui.ErrorProps{
		Subtitle: "An unexpected error occurred while processing this request.",
		Code:     http.StatusInternalServerError,
	})
	slog.Error("internal server error", "err", err, "req", r)
}
