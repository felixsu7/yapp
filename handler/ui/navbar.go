package ui

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type NavbarProps struct {
	LoggedIn    bool
	Username    string
	DisplayName string
}

func navbar(props NavbarProps) Node {
	return heroHead(Group{yappBrand(), navbarBurger()}, navbarMenu(), navbarEnd(props))
}

func yappBrand() Node {
	return A(Class("navbar-item"),
		Href("/home"),
		Img(Class("image"), Src("/public/icon.svg")),
		Strong(
			Class("is-size-4 is-family-code has-text-info"),
			Text("Yapp"),
		),
	)
}

func navbarBurger() Node {
	return A(Class("navbar-burger"),
		XBind("class", "open ? 'navbar-burger is-active' : 'navbar-burger'"),
		XOn("click", "open = !open"),

		Span(Aria("hidden", "true")),
		Span(Aria("hidden", "true")),
		Span(Aria("hidden", "true")),
		Span(Aria("hidden", "true")),
	)
}

func navbarMenu() Node {
	return Group{
		navbarItem(Div(Class("buttons"),
			button("is-info", "/postlist", "Post List"),
		)),
	}
}

func navbarEnd(props NavbarProps) Node {
	return navbarItem(
		Div(Class("buttons"),
			If(!props.LoggedIn, Group{
				button("is-primary", "/login", "Login"),
				button("is-light", "/register", "Register"),
			}),
			If(props.LoggedIn, Group{button("is-info", "/makepost", "New Post"), logoutButton()}),
		))
}

func navbarItem(n ...Node) Node {
	return Div(append(n, Class("navbar-item"))...)
}
