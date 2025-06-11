package ui

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func navbar(session SessionProps) Node {
	return heroHead(Group{yappBrand(), navbarBurger()}, navbarMenu(), navbarEnd(session))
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

func navbarEnd(session SessionProps) Node {
	return navbarItem(
		Div(Class("buttons"),
			If(!session.LoggedIn, Group{
				button("is-primary", "/login", "Login"),
				button("is-light", "/register", "Register"),
			}),
			If(session.LoggedIn, Group{button("is-info", "/newpost", "New Post"), logoutButton()}),
		))
}

func navbarItem(n ...Node) Node {
	return Div(append(n, Class("navbar-item"))...)
}
