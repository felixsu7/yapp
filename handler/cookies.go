package handler

import (
	"errors"
	"net/http"
	"time"
)

// Cookie returns the value of the cookie with the name, returns empty string if there is no associated cookie.
func (ctx *Context) Cookie(name string) string {
	cookie, err := ctx.R.Cookie(name)
	if errors.Is(err, http.ErrNoCookie) {
		return ""
	}

	return cookie.Value
}

// SetCookie sets the cookie into the request, it doesn't check if there is already existing cookie with that name.
func (ctx *Context) SetCookie(name, value string, expires time.Time) {
	cookie := &http.Cookie{
		Name:    name,
		Value:   value,
		Expires: expires,

		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(ctx.W, cookie)
}

// Shorthand for Context.SetCookie(name, "", time.UnixMilli(0)), or deleting the cookie.
func (ctx *Context) DeleteCookie(name string) {
	ctx.SetCookie(name, "", time.UnixMilli(0))
}
