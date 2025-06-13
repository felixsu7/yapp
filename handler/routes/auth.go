package routes

import (
	"errors"
	"net/http"

	"yapp/handler"
	"yapp/handler/ui"
	"yapp/store"
)

type FieldNotFilledError struct {
	Name string
}

func (e FieldNotFilledError) Error() string {
	return "field not filled in: " + e.Name
}

var ErrAlreadyLoggedIn = errors.New("already logged in")

func LoginPage(ctx *handler.Context) error {
	if ctx.Session() != nil {
		return ErrAlreadyLoggedIn
	}

	return ui.LoginPage().Render(ctx.W)
}

func RegisterPage(ctx *handler.Context) error {
	if ctx.Session() != nil {
		return ErrAlreadyLoggedIn
	}

	return ui.RegisterPage().Render(ctx.W)
}

func Logout(ctx *handler.Context) error {
	if ctx.Session() == nil {
		return handler.ErrNotLoggedIn
	}

	session := ctx.Session()
	err := ctx.Store.RevokeSession(ctx, session, true)
	ctx.DeleteCookie(handler.SessionTokenCookie)
	if err != nil {
		return err
	}
	// ctx.W.Header().Set("Hx-Redirect", ctx.R.Header.Get("Hx-Current-Url"))
	// if _, err := ctx.W.Write(nil); err != nil {
	// 	return err
	// }
	http.Redirect(ctx.W, ctx.R, ctx.R.Header.Get("Hx-Current-Url"), http.StatusSeeOther)

	return nil
}

func LoginSubmit(ctx *handler.Context) error {
	if ctx.Session() != nil {
		return ErrAlreadyLoggedIn
	}

	username := ctx.R.FormValue("username")
	password := ctx.R.FormValue("password")

	user, err := ctx.Store.LoginUser(ctx, store.UserForm{
		Username:          username,
		PlaintextPassword: password,
	})
	if err != nil {
		return err
	}

	session, err := ctx.Store.EnsureSession(ctx, user)
	if err != nil {
		return err
	}

	ctx.SetSession(session)

	http.Redirect(ctx.W, ctx.R, "/home", http.StatusMovedPermanently)

	return nil
}

func RegisterSubmit(ctx *handler.Context) error {
	if ctx.Session() != nil {
		return ErrAlreadyLoggedIn
	}

	username := ctx.R.FormValue("username")
	email := ctx.R.FormValue("email")
	password := ctx.R.FormValue("password")
	displayName := ctx.R.FormValue("display_name")

	user, err := ctx.Store.RegisterUser(ctx, store.UserForm{
		Username:          username,
		Email:             email,
		PlaintextPassword: password,
		DisplayName:       displayName,
	})
	if err != nil {
		return err
	}

	session, err := ctx.Store.EnsureSession(ctx, user)
	if err != nil {
		return err
	}

	ctx.SetSession(session)

	http.Redirect(ctx.W, ctx.R, "/home", http.StatusMovedPermanently)

	return nil
}
