package handler

import (
	"errors"
	"net/http"
	"time"

	"yapp/service"
)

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
