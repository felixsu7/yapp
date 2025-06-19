package routes

import (
	"errors"
	"net/http"
	"yapp/handler/ui"
	"yapp/service"
)

func HomePage(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := services.Session.GetByToken(r.Context(), GetSessionToken(r))
		if err != nil {
			if errors.Is(err, service.ErrNotLoggedIn) {
				SafeRender(w, ui.HomePage(ui.SessionProps{}))
				return
			}
			if errors.Is(err, service.ErrSessionNotExist) || errors.Is(err, service.ErrSessionExpired) {
				UnsetSession(w)
				ErrorHandler(w, r, ui.ErrorProps{
					Subtitle: "Invalid session!",
					Code:     http.StatusUnauthorized,
				})
				return
			}

			InternalServerError(w, r, err)
			return
		}

		user, err := services.User.GetByID(r.Context(), session.OwnerID)
		if err != nil {
			InternalServerError(w, r, err)
			return
		}

		props := ui.FromUser(user)
		SafeRender(w, ui.HomePage(props))
	}
}
