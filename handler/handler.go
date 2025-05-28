package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"yapp"
	"yapp/storage"
)

type CustomHandlerFunc func(http.ResponseWriter, *http.Request, *storage.Storage) error

type CustomHandler struct {
	Fn CustomHandlerFunc
	S  *storage.Storage
}

func (h CustomHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	err := h.Fn(w, r, h.S)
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

func MakeWrapper(s *storage.Storage) func(CustomHandlerFunc) http.HandlerFunc {
	return func(hf CustomHandlerFunc) http.HandlerFunc {
		ch := CustomHandler{
			Fn: hf,
			S:  s,
		}

		return ch.ServeHTTP
	}
}
