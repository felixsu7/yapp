package routes

import (
	"yapp/handler"
	"yapp/handler/ui"
)

func HomePage(ctx *handler.Context) error {
	if ctx.Session() == nil {
		return ui.HomePage(ui.SessionProps{}).Render(ctx.W)
	}

	user, err := ctx.User()
	if err != nil {
		return err
	}

	props := ui.FromUser(user)

	page := ui.HomePage(props)

	return page.Render(ctx.W)
}
