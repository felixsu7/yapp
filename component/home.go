package component

import (
	"time"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type HomePageProps struct {
	LoggedIn        bool
	Username        string
	DisplayName     string
	EmailAddress    string
	RegisteredSince time.Time
}

func HomePage(props HomePageProps) Node {
	return baseLayout(Group{title("Yapp: Home"), homePageBody(props)})
}

func homePageBody(props HomePageProps) Node {
	return Section(Class("hero is-fullheight-with-navbar"),
		navbar(),
		heroBody(loginCard(props)),
		footer(),
	)
}

func loginCard(props HomePageProps) Node {
	username := "You are not logged in!"
	alsoKnownAs := "Also known as: " + props.DisplayName
	email := "Your email address is: " + props.EmailAddress
	registeredSince := props.RegisteredSince.Local().Format(time.DateTime)
	if props.LoggedIn {
		username = "You are logged in as: " + props.Username
	}

	return Div(Class("box"),
		H1(Class("title"), Text(username)),
		If(props.LoggedIn, Group{
			If(props.DisplayName != "", H3(Class("subtitle"), Text(alsoKnownAs))),
			Hr(),
			P(Text(registeredSince)),
			If(props.EmailAddress != "", P(Text(email))),
		}),
	)
}
