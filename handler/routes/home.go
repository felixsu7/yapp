package routes

import (
	"yapp/handler"
	"yapp/handler/component"
)

func HomePage(ctx *handler.Context) error {
	if !ctx.LoggedIn() {
		return component.HomePage(component.HomePageProps{}).Render(ctx.W)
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
