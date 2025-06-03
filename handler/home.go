package handler

import (
	"errors"

	"yapp/component"
)

func HomePage(ctx *Context) error {
	err := ctx.LoadSession()
	if err != nil {
		if errors.Is(err, ErrNotLoggedIn) || errors.Is(err, ErrShouldReauth) {
			return component.HomePage(component.HomePageProps{LoggedIn: false}).Render(ctx.W)
		}

		return err
	}

	user, err := ctx.User()
	if err != nil {
		return err
	}

	props := component.HomePageProps{
		LoggedIn:        true,
		Username:        user.Username,
		EmailAddress:    user.Email,
		RegisteredSince: user.CreatedAt,
		DisplayName:     user.DisplayName,
	}

	page := component.HomePage(props)

	return page.Render(ctx.W)
}
