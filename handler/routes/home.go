package routes

import (
	"errors"
	"yapp/handler"
	"yapp/handler/ui"
)

func HomePage(ctx *handler.Context) error {
	user, err := ctx.User()
	if err != nil {
		if errors.Is(err, handler.ErrSessionNotLoaded) {
			return ui.HomePage(ui.SessionProps{}).Render(ctx.W)
		}
		return err
	}

	props := ui.FromUser(user)

	page := ui.HomePage(props)

	return page.Render(ctx.W)
}
