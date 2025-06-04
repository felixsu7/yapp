package routes

import (
	"errors"

	"yapp/handler"
	"yapp/handler/component"
)

func HomePage(ctx *handler.Context) error {
	_, err := ctx.LoadSession()
	if err != nil {
		if errors.Is(err, handler.ErrNotLoggedIn) || errors.Is(err, handler.ErrShouldReauth) {
			return component.HomePage(component.HomePageProps{}).Render(ctx.W)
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
