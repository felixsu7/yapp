package handler

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"
	"yapp"
	"yapp/handler/ui"
	"yapp/service"

	"maragu.dev/gomponents"
)

var ErrAlreadyLoggedIn = errors.New("already logged in")

func SetSession(w http.ResponseWriter, session *service.Session) {
	cookie := &http.Cookie{
		Name:    "session_token",
		Value:   session.Token,
		Expires: session.Expires,

		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(w, cookie)
}

func UnsetSession(w http.ResponseWriter) {
	cookie := &http.Cookie{
		Name:    "session_token",
		Value:   "",
		Expires: time.UnixMilli(0),
		MaxAge:  -1,

		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(w, cookie)
}

func GetSessionToken(r *http.Request) string {
	cookie, err := r.Cookie("session_token")
	if errors.Is(err, http.ErrNoCookie) {
		return ""
	}

	return cookie.Value
}

func SafeRender(w io.Writer, node gomponents.Node) {
	if err := node.Render(w); err != nil {
		slog.Error("error while rendering", "err", err)
	}
}

func ErrorHandler(w http.ResponseWriter, r *http.Request, props ui.ErrorProps) {
	if props.Code == 0 {
		props.Code = http.StatusInternalServerError
	}
	w.WriteHeader(props.Code)
	SafeRender(w, ui.ErrorPage(props))
}

func InternalServerError(w http.ResponseWriter, r *http.Request, err error) {
	ErrorHandler(w, r, ui.ErrorProps{
		Title:    "Internal Server Error",
		Subtitle: "An unexpected error occurred while processing this request.",
		Code:     http.StatusInternalServerError,
	})
	slog.Error("internal server error", "err", err, "req", r)
}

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

func LoginPage(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ShouldBeNotLoggedIn(w, r, services) != nil {
			return
		}

		SafeRender(w, ui.LoginPage(nil))
	}
}

func RegisterPage(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ShouldBeNotLoggedIn(w, r, services) != nil {
			return
		}

		SafeRender(w, ui.RegisterPage(nil))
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

		user, err := services.User.Authenticate(r.Context(), &service.UserLogin{
			Username:          r.FormValue("username"),
			PlaintextPassword: r.FormValue("password"),
		})
		if err != nil {
			if errors.Is(err, service.ErrBadForm) {
				SafeRender(w, ui.LoginPage(err))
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

		user, err := services.User.Create(r.Context(), &service.UserRegisterForm{
			Username:          r.FormValue("username"),
			PlaintextPassword: r.FormValue("password"),
			EmailAddress:      r.FormValue("email"),
			DisplayName:       r.FormValue("display_name"),
		})
		if err != nil {
			if errors.Is(err, service.ErrBadForm) {
				SafeRender(w, ui.RegisterPage(err))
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
