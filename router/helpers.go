package router

import (
	"log/slog"
	"net/http"
)

func internalServerError(w http.ResponseWriter, err error) {
	slog.Error("", slog.Any("error", err))
	http.Error(w, "internal server error", http.StatusInternalServerError)
}
