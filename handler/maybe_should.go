package handler

import (
	"errors"
	"net/http"

	"yapp/handler/ui"
	"yapp/service"
)

func ShouldGetSession(w http.ResponseWriter, r *http.Request, services *service.Services) *service.Session {
	session, err := services.Session.GetByToken(r.Context(), GetSessionToken(r))
	if err != nil {
		if errors.Is(err, service.ErrNotLoggedIn) {
			ErrorHandler(w, r, ui.ErrorProps{
				Subtitle: "You are not logged in!",
				Code:     http.StatusUnauthorized,
			})
			return nil
		}
		if errors.Is(err, service.ErrSessionNotExist) || errors.Is(err, service.ErrSessionExpired) {
			UnsetSession(w)
			ErrorHandler(w, r, ui.ErrorProps{
				Subtitle: "Invalid session!",
				Code:     http.StatusUnauthorized,
			})

			return nil
		}

		InternalServerError(w, r, err)
		return nil
	}
	return session
}

func MaybeGetSession(w http.ResponseWriter, r *http.Request, services *service.Services) (*service.Session, bool) {
	session, err := services.Session.GetByToken(r.Context(), GetSessionToken(r))
	if err != nil && !errors.Is(err, service.ErrNotLoggedIn) {
		if errors.Is(err, service.ErrSessionNotExist) || errors.Is(err, service.ErrSessionExpired) {
			UnsetSession(w)
			ErrorHandler(w, r, ui.ErrorProps{
				Subtitle: "Invalid session!",
				Code:     http.StatusUnauthorized,
			})
			return nil, false
		}

		InternalServerError(w, r, err)
		return nil, false
	}

	return session, true
}

func ShouldBeNotLoggedIn(w http.ResponseWriter, r *http.Request, services *service.Services) error {
	_, err := services.Session.GetByToken(r.Context(), GetSessionToken(r))
	if err != nil && !errors.Is(err, service.ErrNotLoggedIn) {
		InternalServerError(w, r, err)
		return err
	}
	if err == nil {
		ErrorHandler(w, r, ui.ErrorProps{
			Subtitle: "You are already logged in!",
			Code:     http.StatusBadRequest,
		})

		return ErrAlreadyLoggedIn
	}

	return nil
}
