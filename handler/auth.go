package handler

import (
	"fmt"
	"io"
)

func LoginSubmit(ctx *Context) error {
	username := ctx.R.FormValue("username")
	password := ctx.R.FormValue("password")

	user, err := ctx.S.LoginUser(ctx.R.Context(), username, []byte(password))
	if err != nil {
		return err
	}

	fmt.Println(user)

	session, err := ctx.S.EnsureSession(ctx.R.Context(), user)
	if err != nil {
		return err
	}
	fmt.Println(session)

	_, err = io.WriteString(ctx.W, "logged in as: "+user.Username)

	return err
}

func RegisterSubmit(ctx *Context) error {
	username := ctx.R.FormValue("username")
	email := ctx.R.FormValue("email")
	password := ctx.R.FormValue("password")
	displayName := ctx.R.FormValue("display_name")

	user, err := ctx.S.RegisterUser(ctx.R.Context(), username, email, displayName, []byte(password))
	if err != nil {
		return err
	}

	fmt.Println(user)

	session, err := ctx.S.EnsureSession(ctx.R.Context(), user)
	if err != nil {
		return err
	}

	fmt.Println(session)

	_, err = io.WriteString(ctx.W, "logged in as: "+user.Username)

	return err
}
