package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"yapp"
	"yapp/database"
)

type CustomHandlerFunc func(w http.ResponseWriter, r *http.Request, db *database.Database) error

type CustomHandler struct {
	Fn CustomHandlerFunc
	Db *database.Database
}

func (h CustomHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	err := h.Fn(w, r, h.Db)
	if err != nil {
		var appErr yapp.AppError

		var asserted yapp.AppError
		ok := errors.As(err, &asserted)

		if ok {
			appErr = asserted
		} else {
			slog.ErrorContext(r.Context(), err.Error())
		}

		appErr.ServeHTTP(w, r)
	}
}
