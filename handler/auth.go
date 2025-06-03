package handler

import (
	"net/http"
)

func LoginSubmit(ctx *Context) error {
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

func RegisterSubmit(ctx *Context) error {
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
