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
	navbarProps := NavbarProps{
		LoggedIn:    props.LoggedIn,
		Username:    props.Username,
		DisplayName: props.DisplayName,
	}

	return Section(Class("hero is-fullheight-with-navbar"),
		navbar(navbarProps),
		heroBody(loginCard(props)),
		footer(),
	)
}

func loginCard(props HomePageProps) Node {
	username := "You are not logged in!"
	alsoKnownAs := "Also known as: " + props.DisplayName
	email := "Your email address is: " + props.EmailAddress
	registeredSince := props.RegisteredSince.UTC().Format(time.DateTime)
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
