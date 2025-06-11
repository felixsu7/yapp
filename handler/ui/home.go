package ui

import (
	"time"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func HomePage(session SessionProps) Node {
	return baseLayout("Yapp: Home", Section(Class("hero is-fullheight-with-navbar"),
		navbar(session),
		heroBody(loginCard(session)),
		footer(),
	))
}

func loginCard(session SessionProps) Node {
	username := "You are not logged in!"
	alsoKnownAs := "Also known as: " + session.DisplayName
	email := "Your email address is: " + session.EmailAddress
	registeredSince := session.RegisteredSince.UTC().Format(time.DateTime)
	if session.LoggedIn {
		username = "You are logged in as: " + session.Username
	}

	return Div(Class("box"),
		H1(Class("title"), Text(username)),
		If(session.LoggedIn, Group{
			If(session.DisplayName != "", H3(Class("subtitle"), Text(alsoKnownAs))),
			Hr(),
			P(Text(registeredSince)),
			If(session.EmailAddress != "", P(Text(email))),
		}),
	)
}
