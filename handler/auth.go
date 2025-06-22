package handler

import (
	"errors"
	"net/http"

	"yapp"
	"yapp/handler/ui"
	"yapp/service"
)

var ErrAlreadyLoggedIn = errors.New("already logged in")

func LoginPage(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ShouldBeNotLoggedIn(w, r, services) != nil {
			return
		}

		ui.SafeRender(w, ui.LoginPage(nil))
	}
}

func RegisterPage(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ShouldBeNotLoggedIn(w, r, services) != nil {
			return
		}

		ui.SafeRender(w, ui.RegisterPage(nil))
	}
}

func Logout(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := ShouldGetSession(w, r, services)
		if session == nil {
			return
		}

		user, err := services.User.GetByID(r.Context(), session.OwnerID)
		if err != nil {
			InternalServerError(w, r, err)
			return
		}

		if err := services.Session.Expire(r.Context(), session); err != nil {
			InternalServerError(w, r, err)
			return
		}

		if err := services.User.SetSession(r.Context(), user, nil); err != nil {
			InternalServerError(w, r, err)
			return
		}

		UnsetSession(w)

		http.Redirect(w, r, r.Header.Get("Hx-Current-Url"), http.StatusSeeOther)
	}
}

func LoginSubmit(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ShouldBeNotLoggedIn(w, r, services) != nil {
			return
		}

		username := r.FormValue("username")
		password := r.FormValue("password")

		user, err := services.User.Authenticate(r.Context(), &service.UserLoginForm{
			Username:          username,
			PlaintextPassword: password,
		})
		if err != nil {
			if errors.Is(err, service.ErrBadForm) {
				ui.SafeRender(w, ui.LoginPage(errors.Join(err, ui.FormDetails{Username: username})))
				return
			}

			InternalServerError(w, r, err)
			return
		}

		if user.CurrentSession != "" {
			existingSession, err := services.Session.GetByToken(r.Context(), user.CurrentSession)
			if err != nil {
				// TODO handle expired sessions
				InternalServerError(w, r, err)
				return
			}

			if err := services.Session.Expire(r.Context(), existingSession); err != nil {
				InternalServerError(w, r, err)
				return
			}

			user.CurrentSession = ""
		}

		session, err := services.Session.Issue(r.Context(), user)
		if err != nil {
			InternalServerError(w, r, err)
			return
		}

		if err := services.User.SetSession(r.Context(), user, session); err != nil {
			InternalServerError(w, r, err)
			return
		}

		SetSession(w, session)

		http.Redirect(w, r, yapp.RouteHome, http.StatusMovedPermanently)
	}
}

func RegisterSubmit(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ShouldBeNotLoggedIn(w, r, services) != nil {
			return
		}
		username := r.FormValue("username")
		password := r.FormValue("password")
		email := r.FormValue("email")
		displayName := r.FormValue("display_name")

		user, err := services.User.Create(r.Context(), &service.UserRegisterForm{
			Username:          username,
			PlaintextPassword: password,
			EmailAddress:      email,
			DisplayName:       displayName,
		})
		if err != nil {
			if errors.Is(err, service.ErrBadForm) {
				ui.SafeRender(w, ui.RegisterPage(errors.Join(err, ui.FormDetails{Username: username, Email: email, DisplayName: displayName})))
				return
			}

			InternalServerError(w, r, err)
			return
		}

		session, err := services.Session.Issue(r.Context(), user)
		if err != nil {
			InternalServerError(w, r, err)
			return
		}

		if err := services.User.SetSession(r.Context(), user, session); err != nil {
			InternalServerError(w, r, err)
			return
		}

		SetSession(w, session)

		http.Redirect(w, r, yapp.RouteHome, http.StatusMovedPermanently)
	}
}
