package handler

import (
	"net/http"

	"yapp/handler/ui"
	"yapp/service"
)

func HomePage(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := MaybeGetSession(w, r, services)
		if !ok {
			return
		}
		if session == nil {
			ui.SafeRender(w, ui.HomePage(ui.SessionProps{}))
			return
		}

		user, err := services.User.GetByID(r.Context(), session.OwnerID)
		if err != nil {
			InternalServerError(w, r, err)
			return
		}

		props := ui.FromUser(user)
		ui.SafeRender(w, ui.HomePage(props))
	}
}
