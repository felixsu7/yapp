package routes

import (
	"errors"
	"net/http"
	"time"

	"yapp/handler"
	"yapp/handler/component"
)

type FieldNotFilledError struct {
	Name string
}

func (e FieldNotFilledError) Error() string {
	return "field not filled in: " + e.Name
}

func LoginPage(ctx *handler.Context) error {
	_, err := ctx.LoadSession()
	if errors.Is(err, handler.ErrShouldReauth) {
		cookie := &http.Cookie{
			Name:     "session_token",
			Value:    "",
			Path:     "/",
			Expires:  time.Unix(0, 0),
			HttpOnly: true,
		}
		http.SetCookie(ctx.W, cookie)

	}
	if !errors.Is(err, handler.ErrNotLoggedIn) {
		http.Redirect(ctx.W, ctx.R, "/home", http.StatusSeeOther)
	}

	return component.LoginPage().Render(ctx.W)
}

func RegisterPage(ctx *handler.Context) error {
	_, err := ctx.LoadSession()
	if errors.Is(err, handler.ErrShouldReauth) {
		cookie := &http.Cookie{
			Name:     "session_token",
			Value:    "",
			Path:     "/",
			Expires:  time.Unix(0, 0),
			HttpOnly: true,
		}
		http.SetCookie(ctx.W, cookie)

	}

	if !errors.Is(err, handler.ErrNotLoggedIn) {
		http.Redirect(ctx.W, ctx.R, "/home", http.StatusSeeOther)
	}

	return component.RegisterPage().Render(ctx.W)
}

func Logout(ctx *handler.Context) error {
	session, err := ctx.LoadSession()
	if !errors.Is(err, handler.ErrNotLoggedIn) {
		err := ctx.S.RevokeSession(ctx, session, true)
		cookie := &http.Cookie{
			Name:     "session_token",
			Value:    "",
			Path:     "/",
			Expires:  time.Unix(0, 0),
			HttpOnly: true,
		}
		http.SetCookie(ctx.W, cookie)
		if err != nil {
			return err
		}
	}

	ctx.W.Header().Set("HX-Location", "/home")
	_, err = ctx.W.Write(nil)

	return err
}

func LoginSubmit(ctx *handler.Context) error {
	username := ctx.R.FormValue("username")
	password := ctx.R.FormValue("password")

	user, err := ctx.S.LoginUser(ctx, username, []byte(password))
	if err != nil {
		return err
	}

	session, err := ctx.S.EnsureSession(ctx, user)
	if err != nil {
		return err
	}

	err = ctx.SetSessionAndUser(session, user)
	if err != nil {
		return err
	}

	http.Redirect(ctx.W, ctx.R, "/home", http.StatusMovedPermanently)

	return nil
}

func RegisterSubmit(ctx *handler.Context) error {
	username := ctx.R.FormValue("username")
	email := ctx.R.FormValue("email")
	password := ctx.R.FormValue("password")
	displayName := ctx.R.FormValue("display_name")

	user, err := ctx.S.RegisterUser(ctx, username, email, displayName, []byte(password))
	if err != nil {
		return err
	}

	session, err := ctx.S.EnsureSession(ctx, user)
	if err != nil {
		return err
	}

	err = ctx.SetSessionAndUser(session, user)
	if err != nil {
		return err
	}

	http.Redirect(ctx.W, ctx.R, "/home", http.StatusMovedPermanently)

	return nil
}
