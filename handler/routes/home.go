package routes

import (
	"yapp/handler"
	"yapp/handler/ui"
)

func HomePage(ctx *handler.Context) error {
	if !ctx.LoggedIn() {
		return ui.HomePage(ui.HomePageProps{}).Render(ctx.W)
	}

	user, err := ctx.User()
	if err != nil {
		return err
	}

	props := ui.HomePageProps{
		LoggedIn:        true,
		Username:        user.Username,
		EmailAddress:    user.Email,
		RegisteredSince: user.CreatedAt,
		DisplayName:     user.DisplayName.V,
	}

	page := ui.HomePage(props)

	return page.Render(ctx.W)
}
